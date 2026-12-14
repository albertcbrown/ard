package configcmd

import (
	"context"
	"fmt"
	"strings"

	"github.com/albertcbrown/ard/internal/cli"
	"github.com/albertcbrown/ard/internal/config"
	"github.com/albertcbrown/ard/internal/keymap"
)

// Keys is the handler behind `ard config keys`. It prints the effective key
// map as a keyboard: block that can be pasted into a config file, with each
// entry's source (default, repo or local) as a trailing comment. An invalid
// map prints nothing and returns the load errors.
func Keys(_ context.Context, e *cli.Env, _ cli.ConfigKeysOpts) error {
	root, err := config.RepoRoot(e.ConfigPath)
	if err != nil {
		return fmt.Errorf("ard config keys: %w", err)
	}
	res, loadErr := config.Load(root)
	if loadErr != nil {
		return loadErr
	}
	var b strings.Builder
	b.WriteString("keyboard:\n")
	for _, s := range keymap.AllScreens() {
		rows := res.Keyboard.Actions(s)
		if len(rows) == 0 {
			continue
		}
		fmt.Fprintf(&b, "  %s:\n", s)
		for _, a := range rows {
			fmt.Fprintf(&b, "    %s: %s  # %s\n", a.Name, keyValue(a.Keys), res.KeySource(s, a.Name))
		}
	}
	_, err = fmt.Fprint(e.Stdout, b.String())
	return err
}

// keyValue renders keys as a single-quoted YAML scalar or flow list.
func keyValue(keys []string) string {
	q := make([]string, len(keys))
	for i, k := range keys {
		q[i] = "'" + strings.ReplaceAll(k, "'", "''") + "'"
	}
	if len(q) == 1 {
		return q[0]
	}
	return "[" + strings.Join(q, ", ") + "]"
}
