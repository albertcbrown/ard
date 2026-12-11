package snapshot

import "testing"

func TestSortNeedsDedupesAndOrders(t *testing.T) {
	in := []NeedsItem{{Code: "failed", Issue: 9}, {Code: "approval", Issue: 3}, {Code: "failed", Issue: 2}, {Code: "failed", Issue: 9}, {Code: "needs-approval"}}
	got := sortNeeds(in)
	want := []NeedsItem{{Code: "approval", Issue: 3}, {Code: "failed", Issue: 2}, {Code: "failed", Issue: 9}, {Code: "needs-approval"}}
	if len(got) != len(want) {
		t.Fatalf("got %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("[%d] = %+v, want %+v", i, got[i], want[i])
		}
	}
}
