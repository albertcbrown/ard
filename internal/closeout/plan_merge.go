package closeout

import (
	"errors"
	"fmt"
	"strings"
)

// mergeOwnSections returns a committer merge func that puts the job's own
// plan.md sections (own, without "## ") into the copy at the latest head and
// keeps every other part of that copy, so a section another role committed
// after the job's base is not reverted. The caller lists only the sections
// the job changed; an owned section left out keeps the head copy. It fails
// closed when the head copy is ambiguous.
func mergeOwnSections(own []string) func(cur []byte, exists bool, mine []byte) ([]byte, error) {
	return func(cur []byte, exists bool, mine []byte) ([]byte, error) {
		if !exists {
			return mine, nil
		}
		mineSec := map[string]string{}
		for _, o := range own {
			mineSec[o] = "" // listed and absent from the job's copy: removed
		}
		for _, s := range parsePlan(mine).sections {
			if t, ok := mineSec[s.heading]; ok && t == "" {
				mineSec[s.heading] = s.text
			}
		}
		c := parsePlan(cur)
		for _, o := range own {
			n := 0
			for _, s := range c.sections {
				if s.heading == o {
					n++
					if hasSetext(s.text) {
						return nil, errors.New("heading-like line in own section on main")
					}
				}
			}
			if n > 1 {
				return nil, fmt.Errorf("section ## %s appears twice on main", clip(o, 80))
			}
		}
		var b strings.Builder
		emit := func(t string) {
			b.WriteString(t)
			if t != "" && !strings.HasSuffix(t, "\n") && !strings.HasSuffix(t, "\r") {
				b.WriteString("\n")
			}
		}
		emit(c.pre)
		for _, s := range c.sections {
			if t, ok := mineSec[s.heading]; ok {
				if t != "" {
					emit(t)
				}
				delete(mineSec, s.heading)
			} else {
				emit(s.text)
			}
		}
		for _, o := range own { // sections new on main, in the role's order
			if t := mineSec[o]; t != "" {
				emit(t)
			}
		}
		return []byte(b.String()), nil
	}
}
