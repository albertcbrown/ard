package github

import "testing"

func TestStr(t *testing.T) {
	empty, x := "", "x"
	tests := []struct {
		name string
		in   *string
		want string
	}{
		{"nil", nil, ""},
		{"empty", &empty, ""},
		{"value", &x, "x"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := str(tt.in); got != tt.want {
				t.Fatalf("str = %q, want %q", got, tt.want)
			}
		})
	}
}
