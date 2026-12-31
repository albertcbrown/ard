package worker

import (
	"reflect"
	"testing"
)

func TestQuoteEach(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{"nil", nil, []string{}},
		{"empty", []string{}, []string{}},
		{"plain", []string{"a/b.go"}, []string{"`a/b.go`"}},
		{"several", []string{"a", "b c", "d"}, []string{"`a`", "`b c`", "`d`"}},
		{"backquotes", []string{"a`b`.go"}, []string{"`ab.go`"}},
		{"whitespace", []string{"  a   b\tc "}, []string{"`a b c`"}},
		{"blank", []string{"", "  "}, []string{"``", "``"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := quoteEach(tt.in)
			if got == nil || !reflect.DeepEqual(got, tt.want) {
				t.Errorf("quoteEach(%q) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}
