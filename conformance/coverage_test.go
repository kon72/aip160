// Copyright 2026 Taisei Kon
// SPDX-License-Identifier: Apache-2.0

package conformance_test

import (
	"os"
	"regexp"
	"testing"

	"github.com/kon72/aip160/conformance"
)

// specPath is the path of the specification. Both `go test` and Bazel run the
// test in the directory of this package.
const specPath = "../docs/spec.md"

// ruleHeading matches the heading of a rule in the specification, such as
// "### TOKEN-3: TEXT", and captures the identifier of the rule.
var ruleHeading = regexp.MustCompile(`(?m)^### ([A-Z]+-[1-9][0-9]*):`)

// TestRuleCoverage checks that every rule of the specification has a test and
// that every test cites only rules that the specification defines.
func TestRuleCoverage(t *testing.T) {
	t.Parallel()
	spec, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("cannot read the specification: %v", err)
	}
	matches := ruleHeading.FindAllSubmatch(spec, -1)
	rules := make([]string, 0, len(matches))
	defined := make(map[string]bool)
	for _, m := range matches {
		rule := string(m[1])
		if defined[rule] {
			t.Errorf("%s defines %s more than once", specPath, rule)
		}
		defined[rule] = true
		rules = append(rules, rule)
	}
	if len(rules) == 0 {
		t.Fatalf("%s defines no rules", specPath)
	}

	files, err := conformance.Load()
	if err != nil {
		t.Fatalf("conformance.Load() failed: %v", err)
	}
	cited := make(map[string]bool)
	for _, f := range files {
		for _, tc := range f.Tests {
			for _, rule := range tc.Rules {
				if !defined[rule] {
					t.Errorf("test %s cites %s, which %s does not define", tc.ID(f.Suite), rule, specPath)
				}
				cited[rule] = true
			}
		}
	}
	for _, rule := range rules {
		if !cited[rule] {
			t.Errorf("no test cites %s", rule)
		}
	}
}
