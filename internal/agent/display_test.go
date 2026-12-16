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

func TestPlainOrMalformed(t *testing.T) {
	tests := []struct {
		name string
		in   string
		kind agent.LineKind
		text string
	}{
		{"plain", "plain text", agent.KindPlain, "plain text"},
		{"broken json", `{"broken`, agent.KindMalformed, `{"broken`},
		{"indented with crlf", "  {x}\r\n", agent.KindMalformed, "  {x}"},
		{"empty", "", agent.KindPlain, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := agent.PlainOrMalformed([]byte(tt.in))
			if len(got) != 1 || got[0].Kind != tt.kind || got[0].Text != tt.text {
				t.Errorf("PlainOrMalformed(%q) = %+v, want one %s line %q", tt.in, got, tt.kind, tt.text)
			}
		})
	}
}

func TestHeadLines(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		n     int
		lines []string
		more  int
	}{
		{"empty", "", 3, nil, 0},
		{"only newlines", "\n\n", 3, nil, 0},
		{"fewer than n", "a\nb", 5, []string{"a", "b"}, 0},
		{"exactly n", "a\nb", 2, []string{"a", "b"}, 0},
		{"truncated", "a\nb\nc\nd", 2, []string{"a", "b"}, 2},
		{"crlf and trailing newline", "a\r\nb\r\n", 2, []string{"a", "b"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, more := agent.HeadLines(tt.in, tt.n)
			if strings.Join(lines, "|") != strings.Join(tt.lines, "|") || len(lines) != len(tt.lines) || more != tt.more {
				t.Errorf("HeadLines(%q, %d) = %q, %d; want %q, %d", tt.in, tt.n, lines, more, tt.lines, tt.more)
			}
		})
	}
}

func TestResultPreview(t *testing.T) {
	tests := []struct {
		name  string
		in    string
		max   int
		lines []string
		more  int
	}{
		{"empty", "", 3, []string{"(empty)"}, 0},
		{"blank", "  \n ", 3, []string{"(empty)"}, 0},
		{"truncated", "a\nb\nc", 2, []string{"a", "b"}, 1},
		{"short", "a", 3, []string{"a"}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lines, more := agent.ResultPreview(tt.in, tt.max)
			if strings.Join(lines, "|") != strings.Join(tt.lines, "|") || len(lines) != len(tt.lines) || more != tt.more {
				t.Errorf("ResultPreview(%q, %d) = %q, %d; want %q, %d", tt.in, tt.max, lines, more, tt.lines, tt.more)
			}
		})
	}
}
