package triagelevel

import "testing"

func TestSizeRank(t *testing.T) {
	for i, s := range Sizes {
		if got := SizeRank(s); got != i {
			t.Errorf("SizeRank(%q) = %d, want %d", s, got, i)
		}
	}
	want := map[string]int{"S": 0, "M": 1, "L": 2, "XL": 3}
	for v, w := range want {
		if got := SizeRank(v); got != w {
			t.Errorf("SizeRank(%q) = %d, want %d", v, got, w)
		}
	}
	for _, v := range []string{"", "s", "XXL", " M"} {
		if got := SizeRank(v); got != -1 {
			t.Errorf("SizeRank(%q) = %d, want -1", v, got)
		}
	}
}

func TestRiskRank(t *testing.T) {
	want := map[string]int{"low": 0, "medium": 1, "high": 2}
	for v, w := range want {
		if got := RiskRank(v); got != w {
			t.Errorf("RiskRank(%q) = %d, want %d", v, got, w)
		}
	}
	for i, r := range Risks {
		if got := RiskRank(r); got != i {
			t.Errorf("RiskRank(%q) = %d, want %d", r, got, i)
		}
	}
	for _, v := range []string{"", "Low", "critical"} {
		if got := RiskRank(v); got != -1 {
			t.Errorf("RiskRank(%q) = %d, want -1", v, got)
		}
	}
}

func TestIsEscalation(t *testing.T) {
	for _, r := range []string{ReasonSize, ReasonRisk, ReasonArea, ReasonNoSizeRisk} {
		if !IsEscalation(r) {
			t.Errorf("IsEscalation(%q) = false, want true", r)
		}
	}
	for _, r := range []string{"", "other", "Size"} {
		if IsEscalation(r) {
			t.Errorf("IsEscalation(%q) = true, want false", r)
		}
	}
}
