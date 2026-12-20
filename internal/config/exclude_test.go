package config

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestScannerExclude(t *testing.T) {
	tests := []struct {
		name    string
		yaml    string
		wantNil bool
		want    []string
	}{
		{"unset", "overrides: {scanners/cve: {max_open: 3}}\n", true, nil},
		{"null", "overrides: {scanners/cve: {exclude: null}}\n", true, nil},
		{"empty", "overrides: {scanners/cve: {exclude: []}}\n", false, []string{}},
		{"custom replaces", "overrides: {scanners/cve: {exclude: [third_party, a/b]}}\n", false, []string{"third_party", "a/b"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := mustLoad(t, withConfig(t, tc.yaml))
			cve, _ := res.Role(KindScanner, "cve")
			if (cve.Exclude == nil) != tc.wantNil {
				t.Fatalf("Exclude = %#v, nil want %v", cve.Exclude, tc.wantNil)
			}
			if !tc.wantNil && !reflect.DeepEqual(cve.Exclude, tc.want) {
				t.Errorf("Exclude = %#v, want %#v", cve.Exclude, tc.want)
			}
		})
	}
}

func TestScannerExcludeInvalid(t *testing.T) {
	tests := []struct {
		name  string
		list  string
		index int
	}{
		{"empty string", `["", x]`, 0},
		{"dot", `[x, .]`, 1},
		{"absolute", `[x, /abs]`, 1},
		{"dotdot", `[../x]`, 0},
		{"inner dotdot", `[ok, a/../b]`, 1},
		{"trailing slash", `[ok, vendor/]`, 1},
		{"leading dot slash", `["./vendor"]`, 0},
		{"glob star", `["*.go"]`, 0},
		{"glob question", `["a?b"]`, 0},
		{"glob bracket", `["a[b]"]`, 0},
		{"newline", `["a\nb"]`, 0},
		{"too long", fmt.Sprintf(`[x, %q]`, strings.Repeat("a", 201)), 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			errs := loadErrs(t, withConfig(t, "overrides: {scanners/cve: {exclude: "+tc.list+"}}\n"))
			want := fmt.Sprintf(".exclude[%d]", tc.index)
			for _, e := range errs {
				if strings.Contains(e.Error(), want) {
					return
				}
			}
			t.Errorf("no error naming %s in %v", want, errs)
		})
	}
}

func TestScannerExcludeLimits(t *testing.T) {
	list := func(n int) string {
		var s []string
		for i := 0; i < n; i++ {
			s = append(s, fmt.Sprintf("d%d", i))
		}
		return "[" + strings.Join(s, ",") + "]"
	}
	mustLoad(t, withConfig(t, "overrides: {scanners/cve: {exclude: "+list(64)+"}}\n"))
	mustLoad(t, withConfig(t, fmt.Sprintf("overrides: {scanners/cve: {exclude: [%q]}}\n", strings.Repeat("a", 200))))
	errs := loadErrs(t, withConfig(t, "overrides: {scanners/cve: {exclude: "+list(65)+"}}\n"))
	if !strings.Contains(errs.Error(), "at most 64 entries") {
		t.Errorf("errors = %v", errs)
	}
}

func TestScannerExcludeKinds(t *testing.T) {
	errs := loadErrs(t, withConfig(t, "overrides: {scanners/lint: {exclude: [x]}}\n"))
	if !strings.Contains(errs.Error(), "LLM scanner does not support exclude") {
		t.Errorf("LLM scanner: %v", errs)
	}
	for _, role := range []string{"triage/lead", "workers/engineer", "reviewers/eng-review"} {
		errs := loadErrs(t, withConfig(t, "overrides: {"+role+": {exclude: [x]}}\n"))
		if !strings.Contains(errs.Error(), "exclude") {
			t.Errorf("%s: %v", role, errs)
		}
	}
}
