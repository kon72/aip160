// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// stdPackages holds packages of the standard library.
var stdPackages = []flatPackage{
	{
		ID:      "std:errors",
		Name:    "errors",
		PkgPath: "errors",
		GoFiles: []string{stdFile("errors/errors.go")},
	},
	{
		ID:      "std:fmt",
		Name:    "fmt",
		PkgPath: "fmt",
		GoFiles: []string{stdFile("fmt/print.go")},
		Imports: map[string]string{"errors": "std:errors"},
	},
	{
		ID:      "std:os",
		Name:    "os",
		PkgPath: "os",
		GoFiles: []string{stdFile("os/file.go")},
	},
	{
		ID:      "std:testing",
		Name:    "testing",
		PkgPath: "testing",
		GoFiles: []string{stdFile("testing/testing.go")},
	},
}

// tree holds the files of a lint action by path. The package descriptions have
// the form that rules_go writes.
var tree = map[string]string{
	"std.json": describe(stdPackages...),
	// rules_go lists the compiled files of the standard library only when it
	// builds with cgo, which it does not do with the MSVC compiler of Windows.
	"std_without_cgo.json": encode(stdPackages...),

	"out/dep.pkg.json": describe(flatPackage{
		ID:         "//dep",
		PkgPath:    "example.com/dep",
		GoFiles:    []string{"__BAZEL_OUTPUT_BASE__/external/dep/dep.go"},
		ExportFile: "__BAZEL_EXECROOT__/out/dep.x",
	}),
	"external/dep/dep.go": "package dep\n",

	"out/lib.pkg.json": describe(flatPackage{
		ID:         "//lib",
		PkgPath:    "example.com/lib",
		GoFiles:    []string{"__BAZEL_WORKSPACE__/lib/lib.go", "__BAZEL_WORKSPACE__/lib/lib_ignored.go"},
		OtherFiles: []string{"__BAZEL_WORKSPACE__/lib/lib.s"},
		ExportFile: "__BAZEL_EXECROOT__/out/lib.x",
		Imports:    map[string]string{"example.com/dep": "//dep"},
	}),
	"lib/lib.go": `package lib

import (
	"fmt"

	"example.com/dep"
)
`,
	"lib/lib_ignored.go": `//go:build ignore

package lib

import "os"
`,

	// rules_go describes the generated main package of a go_test under the ID of
	// the test. The description of the test sources lists the files of the
	// library that the test embeds and the files of both test packages.
	"out/lib_test~testmain.pkg.json": describe(flatPackage{
		ID:      "//lib:lib_test",
		PkgPath: "testmain",
		GoFiles: []string{"__BAZEL_EXECROOT__/out/testmain.go"},
	}),
	"out/lib_test.pkg.json": describe(flatPackage{
		ID:      "//lib:lib_test",
		PkgPath: "example.com/lib",
		GoFiles: []string{
			"__BAZEL_WORKSPACE__/lib/a_test.go",
			"__BAZEL_WORKSPACE__/lib/lib.go",
			"__BAZEL_WORKSPACE__/lib/lib_ignored.go",
			"__BAZEL_WORKSPACE__/lib/lib_test.go",
		},
		ExportFile: "__BAZEL_EXECROOT__/out/lib_test.x",
		Imports:    map[string]string{"example.com/dep": "//dep"},
	}),
	"lib/a_test.go": `package lib_test

import "example.com/lib"
`,
	"lib/lib_test.go": `package lib

import "testing"
`,

	// A go_test that embeds no library has an import path of its own.
	"out/ext_test.pkg.json": describe(flatPackage{
		ID:         "//ext:ext_test",
		PkgPath:    "ext/ext_test",
		GoFiles:    []string{"__BAZEL_WORKSPACE__/ext/ext_test.go"},
		ExportFile: "__BAZEL_EXECROOT__/out/ext_test.x",
		Imports:    map[string]string{"example.com/lib": "//lib"},
	}),
	"ext/ext_test.go": `package ext_test

import (
	"testing"

	"example.com/lib"
)
`,
}

// stdFile returns the path that rules_go writes for a file of the standard
// library. rules_go joins it with the separator of the operating system.
func stdFile(name string) string {
	return filepath.Join("__BAZEL_OUTPUT_BASE__", "sdk", name)
}

// describe returns the packages in the JSON form of rules_go.
func describe(pkgs ...flatPackage) string {
	var b strings.Builder
	for _, p := range pkgs {
		p.CompiledGoFiles = p.GoFiles
		b.WriteString(encode(p))
	}
	return b.String()
}

// encode returns the packages as JSON objects, one after another.
func encode(pkgs ...flatPackage) string {
	var b strings.Builder
	for _, p := range pkgs {
		data, err := json.Marshal(p)
		if err != nil {
			panic(err)
		}
		b.Write(data)
	}
	return b.String()
}

// writeTree writes the files of tree to a new directory.
func writeTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for name, content := range tree {
		name = filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// writeManifest writes a manifest for the root target to dir. std names the
// list of the standard library.
func writeManifest(t *testing.T, dir, std, root string, pkgs ...string) string {
	t.Helper()
	args := slices.Concat([]string{
		"--root", root,
		"--stdlib", std,
		"--stdlib_archives", "archives",
	}, pkgs)
	name := filepath.Join(dir, "manifest")
	data := []byte(strings.Join(args, "\n") + "\n")
	if err := os.WriteFile(name, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return name
}

func TestRun(t *testing.T) {
	t.Parallel()
	dir := writeTree(t)
	// pkg returns a package of a response. Its paths start in dir.
	pkg := func(p flatPackage) *flatPackage {
		for _, names := range [][]string{p.GoFiles, p.OtherFiles} {
			for i, name := range names {
				names[i] = filepath.Join(dir, name)
			}
		}
		p.CompiledGoFiles = p.GoFiles
		p.ExportFile = filepath.Join(dir, p.ExportFile)
		return &p
	}
	stdErrors := pkg(flatPackage{
		ID:         "std:errors",
		Name:       "errors",
		PkgPath:    "errors",
		GoFiles:    []string{"sdk/errors/errors.go"},
		ExportFile: "archives/errors.a",
	})
	stdFmt := pkg(flatPackage{
		ID:         "std:fmt",
		Name:       "fmt",
		PkgPath:    "fmt",
		GoFiles:    []string{"sdk/fmt/print.go"},
		ExportFile: "archives/fmt.a",
		Imports:    map[string]string{"errors": "std:errors"},
	})
	stdTesting := pkg(flatPackage{
		ID:         "std:testing",
		Name:       "testing",
		PkgPath:    "testing",
		GoFiles:    []string{"sdk/testing/testing.go"},
		ExportFile: "archives/testing.a",
	})
	dep := pkg(flatPackage{
		ID:         "//dep",
		Name:       "dep",
		PkgPath:    "example.com/dep",
		GoFiles:    []string{"external/dep/dep.go"},
		ExportFile: "out/dep.x",
	})
	lib := pkg(flatPackage{
		ID:         "//lib",
		Name:       "lib",
		PkgPath:    "example.com/lib",
		GoFiles:    []string{"lib/lib.go"},
		OtherFiles: []string{"lib/lib.s"},
		ExportFile: "out/lib.x",
		Imports: map[string]string{
			"example.com/dep": "//dep",
			"fmt":             "std:fmt",
		},
	})

	tests := []struct {
		name    string
		request string
		std     string
		root    string
		pkgs    []string
		want    driverResponse
	}{
		{
			name:    "library",
			request: `{"tests": true}`,
			std:     "std.json",
			root:    "//lib",
			pkgs:    []string{"out/dep.pkg.json", "out/lib.pkg.json"},
			want: driverResponse{
				Roots:    []string{"//lib"},
				Packages: []*flatPackage{dep, lib, stdErrors, stdFmt},
			},
		},
		{
			name:    "standard library without cgo",
			request: `{"tests": true}`,
			std:     "std_without_cgo.json",
			root:    "//lib",
			pkgs:    []string{"out/dep.pkg.json", "out/lib.pkg.json"},
			want: driverResponse{
				Roots:    []string{"//lib"},
				Packages: []*flatPackage{dep, lib, stdErrors, stdFmt},
			},
		},
		{
			name:    "test that embeds a library",
			request: `{"tests": true}`,
			std:     "std.json",
			root:    "//lib:lib_test",
			pkgs:    []string{"out/dep.pkg.json", "out/lib_test~testmain.pkg.json", "out/lib_test.pkg.json"},
			want: driverResponse{
				Roots: []string{"//lib:lib_test", "//lib:lib_test_xtest"},
				Packages: []*flatPackage{
					dep,
					pkg(flatPackage{
						ID:         "//lib:lib_test",
						Name:       "lib",
						PkgPath:    "example.com/lib",
						GoFiles:    []string{"lib/lib.go", "lib/lib_test.go"},
						ExportFile: "out/lib_test.x",
						Imports: map[string]string{
							"example.com/dep": "//dep",
							"fmt":             "std:fmt",
							"testing":         "std:testing",
						},
					}),
					{
						ID:              "//lib:lib_test_xtest",
						Name:            "lib_test",
						PkgPath:         "example.com/lib_test",
						GoFiles:         []string{filepath.Join(dir, "lib/a_test.go")},
						CompiledGoFiles: []string{filepath.Join(dir, "lib/a_test.go")},
						Imports: map[string]string{
							"example.com/lib": "//lib:lib_test",
						},
					},
					stdErrors,
					stdFmt,
					stdTesting,
				},
			},
		},
		{
			name:    "request without tests",
			request: `{"tests": false}`,
			std:     "std.json",
			root:    "//lib:lib_test",
			pkgs:    []string{"out/dep.pkg.json", "out/lib_test~testmain.pkg.json", "out/lib_test.pkg.json"},
			want: driverResponse{
				Roots: []string{"//lib:lib_test"},
				Packages: []*flatPackage{
					dep,
					pkg(flatPackage{
						ID:         "//lib:lib_test",
						Name:       "lib",
						PkgPath:    "example.com/lib",
						GoFiles:    []string{"lib/lib.go"},
						ExportFile: "out/lib_test.x",
						Imports: map[string]string{
							"example.com/dep": "//dep",
							"fmt":             "std:fmt",
						},
					}),
					stdErrors,
					stdFmt,
				},
			},
		},
		{
			name:    "test with external test files only",
			request: `{"tests": true}`,
			std:     "std.json",
			root:    "//ext:ext_test",
			pkgs:    []string{"out/dep.pkg.json", "out/lib.pkg.json", "out/ext_test.pkg.json"},
			want: driverResponse{
				Roots: []string{"//ext:ext_test_xtest"},
				Packages: []*flatPackage{
					dep,
					{
						ID:              "//ext:ext_test_xtest",
						Name:            "ext_test",
						PkgPath:         "ext/ext_test_test",
						GoFiles:         []string{filepath.Join(dir, "ext/ext_test.go")},
						CompiledGoFiles: []string{filepath.Join(dir, "ext/ext_test.go")},
						Imports: map[string]string{
							"example.com/lib": "//lib",
							"testing":         "std:testing",
						},
					},
					lib,
					stdErrors,
					stdFmt,
					stdTesting,
				},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			manifest := writeManifest(t, t.TempDir(), test.std, test.root, test.pkgs...)
			var out bytes.Buffer
			err := run(strings.NewReader(test.request), &out, manifest, dir)
			if err != nil {
				t.Fatalf("run() failed: %v", err)
			}
			var got driverResponse
			if err := json.Unmarshal(out.Bytes(), &got); err != nil {
				t.Fatalf("run() wrote %q: %v", out.String(), err)
			}
			test.want.Compiler = "gc"
			test.want.Arch = runtime.GOARCH
			if diff := cmp.Diff(test.want, got); diff != "" {
				t.Errorf("run() wrote an unexpected response (-want +got):\n%s", diff)
			}
		})
	}
}

func TestRunUnknownRoot(t *testing.T) {
	t.Parallel()
	dir := writeTree(t)
	manifest := writeManifest(t, dir, "std.json", "//unknown", "out/lib.pkg.json")
	var out bytes.Buffer
	err := run(strings.NewReader(`{"tests": true}`), &out, manifest, dir)
	if err == nil {
		t.Errorf("run() wrote %q, want an error", out.String())
	}
}
