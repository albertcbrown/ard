package api

import (
	"errors"
	"fmt"
	"testing"
)

func TestStatusErrorError(t *testing.T) {
	tests := []struct {
		name string
		err  *StatusError
		want string
	}{
		{"forbidden", &StatusError{Code: 403, Reason: "Forbidden", Message: "no"}, "kube: status 403 Forbidden: no"},
		{"empty fields", &StatusError{}, "kube: status 0 : "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.Error(); got != tt.want {
				t.Errorf("Error() = %q, want %q", got, tt.want)
			}
		})
	}

	t.Run("wrapped", func(t *testing.T) {
		var err error = &StatusError{Code: 403, Reason: "Forbidden", Message: "no"}
		wrapped := fmt.Errorf("x: %w", err)
		var se *StatusError
		if !errors.As(wrapped, &se) {
			t.Fatal("errors.As did not find StatusError")
		}
		if got, want := se.Error(), "kube: status 403 Forbidden: no"; got != want {
			t.Errorf("Error() = %q, want %q", got, want)
		}
	})
}
