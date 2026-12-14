package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestChecked(t *testing.T) {
	if got := checkbox(true); got != "[x]" {
		t.Errorf("checkbox(true) = %q", got)
	}
	if got := checkbox(false); got != "[ ]" {
		t.Errorf("checkbox(false) = %q", got)
	}
}

func TestIlBarRows(t *testing.T) {
	m := listModel(60, 20)
	sts, lbls := m.ilBarItems()
	if len(sts) == 0 {
		t.Fatal("fixture has no statuses")
	}
	m.il.bar = true
	m.il.statuses = map[string]bool{sts[0]: true}
	if len(lbls) > 0 {
		m.il.label = lbls[0]
	}
	rows := ilBarRows(m, 60, 20)
	if len(rows) != 1+len(sts)+len(lbls) {
		t.Fatalf("got %d rows, want %d", len(rows), 1+len(sts)+len(lbls))
	}
	if !strings.Contains(ansi.Strip(rows[0]), "Filter") {
		t.Errorf("row 0 = %q", rows[0])
	}
	for i, s := range sts {
		row := ansi.Strip(rows[1+i])
		want := "[ ]"
		if i == 0 {
			want = "[x]"
		}
		if !strings.Contains(row, want+" status: "+s) {
			t.Errorf("status row %q lacks %q", row, want)
		}
	}
	for i, l := range lbls {
		row := ansi.Strip(rows[1+len(sts)+i])
		want := "[ ]"
		if i == 0 {
			want = "[x]"
		}
		if !strings.Contains(row, want+" label: "+l) {
			t.Errorf("label row %q lacks %q", row, want)
		}
	}
	for _, r := range rows {
		if w := ansi.StringWidth(r); w > 60 {
			t.Errorf("row width %d > 60: %q", w, r)
		}
	}
}

func TestIlBarRowsScroll(t *testing.T) {
	m := listModel(60, 20)
	sts, lbls := m.ilBarItems()
	n := len(sts) + len(lbls)
	if n < 3 {
		t.Skip("fixture has too few bar items")
	}
	m.il.bar = true
	m.il.barSel = n - 1
	rows := ilBarRows(m, 60, 3)
	if len(rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(rows))
	}
	last := ansi.Strip(rows[2])
	if !strings.Contains(last, "[ ]") {
		t.Errorf("last row %q is not the selected final item", last)
	}
	// h=1 clamps room to one item; barSel beyond the items must not panic.
	m.il.barSel = n + 10
	if got := ilBarRows(m, 60, 1); len(got) != 1 {
		t.Errorf("h=1, barSel past end: got %d rows, want 1", len(got))
	}
	m.il.barSel = 0
	if got := ilBarRows(m, 60, 1); len(got) != 2 {
		t.Errorf("h=1: got %d rows, want 2", len(got))
	}
}
