package config

import "strings"

// dockerfileNeedsAgentImage reports whether a FROM line's image is the plain
// $AGENT_IMAGE or ${AGENT_IMAGE}, so the build needs ARD_AGENT_IMAGE. A form
// with a fallback (${AGENT_IMAGE:-x}) does not need it. Comments are skipped,
// backslash continuations joined, FROM flags ignored, FROM matched in any case.
func dockerfileNeedsAgentImage(src []byte) bool {
	var logical []string
	var cur strings.Builder
	for _, line := range strings.Split(strings.ReplaceAll(string(src), "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if strings.HasPrefix(t, "#") {
			continue // a comment line, also inside a continuation
		}
		if strings.HasSuffix(t, "\\") {
			cur.WriteString(strings.TrimSuffix(t, "\\"))
			cur.WriteByte(' ')
			continue
		}
		cur.WriteString(t)
		logical = append(logical, cur.String())
		cur.Reset()
	}
	if cur.Len() > 0 {
		logical = append(logical, cur.String())
	}
	for _, l := range logical {
		f := strings.Fields(l)
		if len(f) < 2 || !strings.EqualFold(f[0], "FROM") {
			continue
		}
		for _, tok := range f[1:] {
			if strings.HasPrefix(tok, "--") {
				continue
			}
			if tok == "$AGENT_IMAGE" || tok == "${AGENT_IMAGE}" {
				return true
			}
			break
		}
	}
	return false
}
