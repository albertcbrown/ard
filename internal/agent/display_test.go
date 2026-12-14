package agent_test

import (
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/agent"
)

func TestSummary(t *testing.T) {
	tests := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"short", "hello", 10, "hello"},
		{"exact length", "hello", 5, "hello"},
		{"truncated", "hello world", 5, "hell…"},
		{"multi-line", "first\nsecond", 20, "first"},
		{"crlf", "first\r\nsecond", 20, "first"},
		{"leading blanks", "\n\n  first\nsecond", 20, "first"},
		{"multibyte", "héllo wörld", 6, "héllo…"},
		{"empty", "", 10, ""},
		{"whitespace only", "  \n ", 10, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := agent.Summary(tt.in, tt.n); got != tt.want {
				t.Errorf("Summary(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
			}
		})
	}
}

func TestResultSummary(t *testing.T) {
	long := strings.Repeat("x", agent.MaxArg+20)
	cut := strings.Repeat("x", agent.MaxArg-1) + "…"
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", "(empty)"},
		{"whitespace only", "  \n", "(empty)"},
		{"single line", "ok", "ok"},
		{"several lines", "a\nb\nc", "a (3 lines)"},
		{"trailing newline", "a\n", "a"},
		{"long first line", long, cut},
		{"long multi-line", long + "\nb", cut + " (2 lines)"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := agent.ResultSummary(tt.in); got != tt.want {
				t.Errorf("ResultSummary(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
