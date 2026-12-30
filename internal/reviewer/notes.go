package reviewer

import "strings"

// maxNotesBytes caps the per-finding notes handed to the reviewer.
const maxNotesBytes = 16 << 10

// findingNotes returns the "## Review findings" section of a worker report
// (up to the next "## " heading outside a code fence), or "" when there is
// none. The result is capped at maxNotesBytes.
func findingNotes(report string) string {
	var out []string
	in, fence := false, false
	for _, line := range strings.Split(report, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			fence = !fence
		}
		if !fence && strings.HasPrefix(line, "## ") {
			if in {
				break
			}
			in = strings.TrimSpace(line) == "## Review findings"
		}
		if in {
			out = append(out, line)
		}
	}
	s := strings.TrimSpace(strings.Join(out, "\n"))
	if s == "" || s == "## Review findings" {
		return ""
	}
	if len(s) > maxNotesBytes {
		s = strings.ToValidUTF8(s[:maxNotesBytes], "") + "\n[truncated]\n"
	}
	return s + "\n"
}
