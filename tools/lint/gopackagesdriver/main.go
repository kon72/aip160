// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

// The gopackagesdriver command describes the Go packages of one Bazel target to
// golangci-lint.
//
// golangci-lint loads packages through the go/packages library. When the
// GOPACKAGESDRIVER environment variable names a program, the library runs that
// program in place of `go list` and reads the packages from its standard
// output. A Bazel action cannot run `go list`, because it has no module cache
// and no network.
//
// This command runs neither the go command nor Bazel. It reads the files that
// rules_go builds for the target and its dependencies: a description of each
// package, the sources, and the export data. It ignores the patterns in its
// arguments and answers with the packages of the target. A go_test target has
// up to two packages, because the files of an external test package, such as
// package filter_test, come with the files of the package that they test.
//
// The GOPACKAGESDRIVER_MANIFEST environment variable names a file that holds
// one argument on each line:
//
//	--root LABEL
//	--stdlib FILE
//	--stdlib_archives DIRECTORY
//	FILE...
//
// LABEL is the target. The first FILE lists the packages of the standard
// library, and DIRECTORY holds their compiled archives. Each other FILE
// describes one package. Paths start in the working directory. The lint aspect
// in ../golangci_lint.bzl writes the manifest.
//
// The command does not support cgo outside the standard library.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

const (
	manifestEnv = "GOPACKAGESDRIVER_MANIFEST"

	// externalSuffix ends the ID of an external test package.
	externalSuffix = "_xtest"

	// testMainPath is the import path of the main package that rules_go generates
	// for a go_test.
	testMainPath = "testmain"
)

// placeholders are the prefixes that rules_go writes in place of the workspace,
// the execution root, and the output base. A lint action finds the files of all
// three under its working directory.
var placeholders = []string{"__BAZEL_EXECROOT__/", "__BAZEL_OUTPUT_BASE__/", "__BAZEL_WORKSPACE__/"}

// driverRequest holds the part of a go/packages request that changes the
// answer.
type driverRequest struct {
	Tests bool `json:"tests"`
}

// driverResponse is the answer that go/packages reads.
//
//nolint:tagliatelle // go/packages uses the Go field names.
type driverResponse struct {
	Compiler string         `json:"Compiler"`
	Arch     string         `json:"Arch"`
	Roots    []string       `json:"Roots"`
	Packages []*flatPackage `json:"Packages"`
}

// flatPackage is the JSON form of a package, both in a file of rules_go and in
// a response.
//
//nolint:tagliatelle // rules_go and go/packages use the Go field names.
type flatPackage struct {
	ID              string            `json:"ID"`
	Name            string            `json:"Name,omitempty"`
	PkgPath         string            `json:"PkgPath,omitempty"`
	GoFiles         []string          `json:"GoFiles,omitempty"`
	CompiledGoFiles []string          `json:"CompiledGoFiles,omitempty"`
	OtherFiles      []string          `json:"OtherFiles,omitempty"`
	ExportFile      string            `json:"ExportFile,omitempty"`
	Imports         map[string]string `json:"Imports,omitempty"`
}

// manifest holds the arguments of one lint action.
type manifest struct {
	root           string
	stdlib         string
	stdlibArchives string
	packages       []string
}

// loader collects the packages of a manifest.
type loader struct {
	dir   string // where the paths start
	tests bool   // whether the packages include the test files

	pkgs map[string]*flatPackage // by ID
	std  map[string]string       // standard library IDs by import path
}

func main() {
	dir, err := os.Getwd()
	if err == nil {
		err = run(os.Stdin, os.Stdout, os.Getenv(manifestEnv), dir)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gopackagesdriver:", err)
		os.Exit(1)
	}
}

// run reads a request from r and writes the response to w. The paths in the
// manifest start in dir.
func run(r io.Reader, w io.Writer, manifestName, dir string) error {
	var req driverRequest
	if err := json.NewDecoder(r).Decode(&req); err != nil {
		return fmt.Errorf("read the request: %w", err)
	}
	if manifestName == "" {
		return errors.New(manifestEnv + " is not set")
	}
	m, err := readManifest(manifestName)
	if err != nil {
		return err
	}
	l := &loader{
		dir:   dir,
		tests: req.Tests,
		pkgs:  make(map[string]*flatPackage),
		std:   make(map[string]string),
	}
	if err = l.addStdlib(m.stdlib, m.stdlibArchives); err != nil {
		return err
	}
	for _, name := range m.packages {
		if err = l.addPackages(name); err != nil {
			return err
		}
	}
	resp, err := l.response(m.root)
	if err != nil {
		return err
	}
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		return fmt.Errorf("write the response: %w", err)
	}
	return nil
}

// readManifest reads the arguments in the named file.
func readManifest(name string) (*manifest, error) {
	data, err := os.ReadFile(name) // #nosec G304 G703 -- Bazel names the manifest.
	if err != nil {
		return nil, fmt.Errorf("read the manifest: %w", err)
	}
	m := new(manifest)
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.StringVar(&m.root, "root", "", "")
	flags.StringVar(&m.stdlib, "stdlib", "", "")
	flags.StringVar(&m.stdlibArchives, "stdlib_archives", "", "")
	args := strings.Split(strings.TrimSpace(string(data)), "\n")
	if err := flags.Parse(args); err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	m.packages = flags.Args()
	return m, nil
}

// readPackages decodes the packages in a file of rules_go, which holds one JSON
// object for each package.
func readPackages(name string) ([]*flatPackage, error) {
	data, err := os.ReadFile(name) // #nosec G304 -- The manifest names the file.
	if err != nil {
		return nil, fmt.Errorf("read the packages: %w", err)
	}
	var pkgs []*flatPackage
	for dec := json.NewDecoder(bytes.NewReader(data)); dec.More(); {
		p := new(flatPackage)
		if err := dec.Decode(p); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs, nil
}

// path returns the absolute form of a path in a manifest or in a file of
// rules_go. rules_go joins the paths of the standard library with the separator
// of the operating system, which is a backslash on Windows.
func (l *loader) path(name string) string {
	name = filepath.ToSlash(name)
	for _, prefix := range placeholders {
		if rest, ok := strings.CutPrefix(name, prefix); ok {
			name = rest
			break
		}
	}
	return filepath.Join(l.dir, name)
}

// paths replaces each path in names with its absolute form.
func (l *loader) paths(names []string) {
	for i, name := range names {
		names[i] = l.path(name)
	}
}

// addStdlib adds the packages of the standard library. The list of rules_go
// names no export data, which golangci-lint needs for each package that another
// one imports. The archive of a package holds it.
func (l *loader) addStdlib(list, archives string) error {
	pkgs, err := readPackages(l.path(list))
	if err != nil {
		return err
	}
	for _, p := range pkgs {
		l.paths(p.GoFiles)
		l.paths(p.CompiledGoFiles)
		// rules_go lists the compiled files only when it builds with cgo, which it
		// does not do with the MSVC compiler of Windows. Without cgo, the compiler
		// reads the Go files.
		if len(p.CompiledGoFiles) == 0 {
			p.CompiledGoFiles = p.GoFiles
		}
		p.ExportFile = l.path(filepath.Join(archives, p.PkgPath+".a"))
		l.std[p.PkgPath] = p.ID
		l.pkgs[p.ID] = p
	}
	return nil
}

// addPackages adds the packages that a file of rules_go describes.
func (l *loader) addPackages(name string) error {
	pkgs, err := readPackages(l.path(name))
	if err != nil {
		return err
	}
	for _, p := range pkgs {
		// rules_go gives the generated main package of a go_test the ID of the
		// package that holds the test sources. golangci-lint does not lint it.
		if p.PkgPath == testMainPath {
			continue
		}
		if err := l.add(p); err != nil {
			return err
		}
	}
	return nil
}

// add adds the package that p describes, and the external test package when p
// lists files of one. It reads the imports from the files, because rules_go
// names only the imports from outside the standard library.
func (l *loader) add(p *flatPackage) error {
	l.paths(p.OtherFiles)
	in := &flatPackage{
		ID:         p.ID,
		PkgPath:    p.PkgPath,
		OtherFiles: p.OtherFiles,
		ExportFile: l.path(p.ExportFile),
		Imports:    make(map[string]string),
	}
	ex := &flatPackage{
		ID:      p.ID + externalSuffix,
		PkgPath: p.PkgPath + "_test",
		Imports: make(map[string]string),
	}
	fset := token.NewFileSet()
	for _, name := range p.CompiledGoFiles {
		name = l.path(name)
		test := strings.HasSuffix(name, "_test.go")
		if test && !l.tests {
			continue
		}
		// rules_go lists every source file, and the compiler skips the ones whose
		// build constraints do not match.
		if ok, err := build.Default.MatchFile(filepath.Split(name)); err != nil {
			return fmt.Errorf("match the build constraints: %w", err)
		} else if !ok {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.ImportsOnly)
		if err != nil {
			return fmt.Errorf("read the imports: %w", err)
		}
		q := in
		if test && strings.HasSuffix(f.Name.Name, "_test") {
			q = ex
		}
		q.Name = f.Name.Name
		q.GoFiles = append(q.GoFiles, name)
		for _, spec := range f.Imports {
			path, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return fmt.Errorf("%s: %w", name, err)
			}
			id, ok := p.Imports[path]
			if !ok {
				id, ok = l.std[path]
			}
			// An external test imports the package that it tests, which is not a
			// dependency when the go_test embeds the library.
			if !ok && q == ex && path == p.PkgPath {
				id, ok = p.ID, true
			}
			if ok {
				q.Imports[path] = id
			}
		}
	}
	for _, q := range []*flatPackage{in, ex} {
		if len(q.GoFiles) > 0 {
			q.CompiledGoFiles = q.GoFiles
			l.pkgs[q.ID] = q
		}
	}
	return nil
}

// response answers with the packages of the root target and every package that
// they import.
func (l *loader) response(root string) (*driverResponse, error) {
	resp := &driverResponse{
		Compiler: build.Default.Compiler,
		Arch:     build.Default.GOARCH,
	}
	for _, id := range []string{root, root + externalSuffix} {
		if l.pkgs[id] != nil {
			resp.Roots = append(resp.Roots, id)
		}
	}
	if len(resp.Roots) == 0 {
		return nil, fmt.Errorf("no package has the ID %s", root)
	}
	seen := make(map[string]bool)
	for todo := slices.Clone(resp.Roots); len(todo) > 0; {
		id := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		p := l.pkgs[id]
		if p == nil || seen[id] {
			continue
		}
		seen[id] = true
		resp.Packages = append(resp.Packages, p)
		for _, dep := range p.Imports {
			todo = append(todo, dep)
		}
	}
	slices.SortFunc(resp.Packages, func(a, b *flatPackage) int {
		return strings.Compare(a.ID, b.ID)
	})
	return resp, nil
}
