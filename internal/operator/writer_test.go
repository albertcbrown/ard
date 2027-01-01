package operator

import (
	"errors"
	"os"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/labels"
	"github.com/albertcbrown/ard/internal/mirror"
)

func TestOpErrorWrapsCause(t *testing.T) {
	cause := errors.New("disk full")
	err := error(&opError{op: "append", err: cause})
	if got := err.Error(); got != "append: disk full" {
		t.Fatalf("Error() = %q", got)
	}
	if !errors.Is(err, cause) {
		t.Fatal("errors.Is does not reach the cause")
	}
	if errors.Unwrap(err) != cause {
		t.Fatal("Unwrap did not return the cause")
	}
}

func TestAppendFailureIsOpError(t *testing.T) {
	w, _, err := OpenWriter(t.TempDir(), 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	err = w.Append(Record{Text: "x"})
	var oe *opError
	if !errors.As(err, &oe) {
		t.Fatalf("err = %v, want *opError", err)
	}
	if oe.op != "append" {
		t.Fatalf("op = %q", oe.op)
	}
	if !errors.Is(err, os.ErrClosed) {
		t.Fatalf("err = %v, want os.ErrClosed", err)
	}
	if !strings.HasPrefix(err.Error(), "append: ") {
		t.Fatalf("message = %q", err.Error())
	}
}

func TestNeedsHumanAdded(t *testing.T) {
	tests := []struct {
		name string
		ev   mirror.Event
		want bool
	}{
		{"needs-human", mirror.Event{Added: []string{labels.NeedsHuman}}, true},
		{"other label", mirror.Event{Added: []string{"ard:p1"}}, false},
		{"empty", mirror.Event{}, false},
		{"mixed", mirror.Event{Added: []string{"ard:p1", labels.NeedsHuman}}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := NeedsHumanAdded(tt.ev); got != tt.want {
				t.Fatalf("got %v, want %v", got, tt.want)
			}
		})
	}
}
