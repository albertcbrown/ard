package docscheck

import (
	"fmt"
	"io/fs"
	"strings"

	"github.com/albertcbrown/ard/internal/keymap"
)

// CheckKeymap compares the action table in page (a path in fsys) with the
// registry rows in actions. Table rows look like
// "| scope | `action` | `k1`, `k2` | description |". It returns one problem
// per missing, extra or differing row.
func CheckKeymap(fsys fs.FS, page string, actions []keymap.Action) ([]string, error) {
	data, err := fs.ReadFile(fsys, page)
	if err != nil {
		return nil, err
	}
	type row struct{ keys, desc string }
	doc := map[string]row{}
	var order []string
	var problems []string
	for i, line := range strings.Split(string(data), "\n") {
		cells := splitRow(line)
		if len(cells) != 4 || !strings.HasPrefix(cells[1], "`") || !strings.HasPrefix(cells[2], "`") {
			continue
		}
		id := cells[0] + " " + strings.Trim(cells[1], "`")
		if _, dup := doc[id]; dup {
			problems = append(problems, fmt.Sprintf("%s:%d: duplicate row %s", page, i+1, id))
			continue
		}
		doc[id] = row{keys: cells[2], desc: cells[3]}
		order = append(order, id)
	}
	seen := map[string]bool{}
	for _, a := range actions {
		id := string(a.Screen) + " " + a.Name
		seen[id] = true
		r, ok := doc[id]
		if !ok {
			problems = append(problems, fmt.Sprintf("%s: missing row %s", page, id))
			continue
		}
		quoted := make([]string, len(a.Keys))
		for i, k := range a.Keys {
			quoted[i] = "`" + k + "`"
		}
		if want := strings.Join(quoted, ", "); r.keys != want {
			problems = append(problems, fmt.Sprintf("%s: row %s has keys %s, registry has %s", page, id, r.keys, want))
		}
		if r.desc != a.Desc {
			problems = append(problems, fmt.Sprintf("%s: row %s has description %q, registry has %q", page, id, r.desc, a.Desc))
		}
	}
	for _, id := range order {
		if !seen[id] {
			problems = append(problems, fmt.Sprintf("%s: extra row %s is not in the registry", page, id))
		}
	}
	return problems, nil
}

// splitRow splits a markdown table row into trimmed cells. It returns nil
// for a line that is not a row.
func splitRow(line string) []string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "|") || !strings.HasSuffix(line, "|") {
		return nil
	}
	parts := strings.Split(line[1:len(line)-1], "|")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}
