package triagelevel

import "testing"

func TestValidArea(t *testing.T) {
	for _, a := range Areas {
		if !ValidArea(a) {
			t.Errorf("ValidArea(%q) = false, want true", a)
		}
	}
	for _, v := range []string{"", "Security", "data_loss", " security", "unknown"} {
		if ValidArea(v) {
			t.Errorf("ValidArea(%q) = true, want false", v)
		}
	}
}
