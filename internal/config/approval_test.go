package config

import (
	"reflect"
	"testing"
)

func TestApprovalPolicy(t *testing.T) {
	tests := []struct {
		name, yaml, mode string
		require          bool
		size, risk       string
		areas            []string
	}{
		{"default", "max_pods: 3\n", "manual", true, "M", "medium", []string{"security", "privacy"}},
		{"alias false", "require_approval: false\n", "off", false, "M", "medium", []string{"security", "privacy"}},
		{"alias true", "require_approval: true\n", "manual", true, "M", "medium", []string{"security", "privacy"}},
		{"auto limits", "approval:\n  mode: auto\n  auto:\n    max_size: s\n    max_risk: LOW\n    hold_areas: [Auth]\n", "auto", true, "S", "low", []string{"auth"}},
		{"auto empty areas", "approval:\n  mode: auto\n  auto:\n    hold_areas: []\n", "auto", true, "M", "medium", nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			res := mustLoad(t, withConfig(t, tc.yaml))
			a := res.Approval
			if a.Mode != tc.mode || res.RequireApproval != tc.require || a.Auto.MaxSize != tc.size || a.Auto.MaxRisk != tc.risk ||
				!reflect.DeepEqual(a.Auto.HoldAreas, tc.areas) {
				t.Errorf("got %+v require=%v", a, res.RequireApproval)
			}
		})
	}
}

func TestApprovalErrors(t *testing.T) {
	tests := []struct {
		name, yaml string
		want       wantErr
	}{
		{"unknown", "approval:\n  foo: 1\n", wantErr{".ard/config.yaml", "approval.foo", "unknown key"}},
		{"unknown auto", "approval:\n  mode: auto\n  auto:\n    foo: 1\n", wantErr{".ard/config.yaml", "approval.auto.foo", "unknown key"}},
		{"bad mode", "approval:\n  mode: sometimes\n", wantErr{".ard/config.yaml", "approval.mode", "must be manual"}},
		{"bad size", "approval:\n  mode: auto\n  auto:\n    max_size: XL\n", wantErr{".ard/config.yaml", "approval.auto.max_size", "must be S, M or L"}},
		{"bad risk", "approval:\n  mode: auto\n  auto:\n    max_risk: huge\n", wantErr{".ard/config.yaml", "approval.auto.max_risk", "must be low"}},
		{"auto block under manual", "approval:\n  auto:\n    max_size: S\n", wantErr{".ard/config.yaml", "approval.auto", "only valid"}},
		{"both keys", "require_approval: false\napproval:\n  mode: auto\n", wantErr{".ard/config.yaml", "approval.mode", "require_approval"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assertErr(t, loadErrs(t, withConfig(t, tc.yaml)), tc.want)
		})
	}
}
