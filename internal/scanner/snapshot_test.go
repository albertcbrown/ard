package scanner

import "testing"

func TestSnapshotSorted(t *testing.T) {
	s := Snapshot{
		Rows:         map[string]Row{"c": {Fingerprint: "c"}, "a": {Fingerprint: "a"}, "b": {Fingerprint: "b"}},
		Suppressions: map[string]Suppression{"z": {Fingerprint: "z"}, "x": {Fingerprint: "x"}, "y": {Fingerprint: "y"}},
	}
	rows, sups := s.Sorted()
	if len(rows) != 3 || rows[0].Fingerprint != "a" || rows[1].Fingerprint != "b" || rows[2].Fingerprint != "c" {
		t.Errorf("rows = %+v, want a, b, c", rows)
	}
	if len(sups) != 3 || sups[0].Fingerprint != "x" || sups[1].Fingerprint != "y" || sups[2].Fingerprint != "z" {
		t.Errorf("suppressions = %+v, want x, y, z", sups)
	}

	rows, sups = Snapshot{}.Sorted()
	if rows == nil || sups == nil || len(rows) != 0 || len(sups) != 0 {
		t.Errorf("empty snapshot: rows = %v, sups = %v, want empty non-nil", rows, sups)
	}
}
