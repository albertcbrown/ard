package config

import (
	"fmt"
	"io/fs"
	"strings"

	"gopkg.in/yaml.v3"

	"github.com/albertcbrown/ard/internal/keymap"
)

// LocalConfigPath is the per-operator config file next to .ard/config.yaml.
// It may hold only a keyboard: block and is never checked in: it is
// gitignored, both commit guards reject it, and ard never copies it into a
// job worktree or an agent input.
const LocalConfigPath = ".ard/config.local.yaml"

type keyOverrides = map[keymap.Screen]map[string][]string

// parseKeyboard reads a keyboard: mapping (screen -> action -> key or list
// of keys). Unknown screens and actions are reported later, by keymap.
func parseKeyboard(n *yaml.Node, file string) (keyOverrides, Errors) {
	if n.Tag == "!!null" {
		return nil, nil
	}
	if n.Kind != yaml.MappingNode {
		return nil, Errors{{File: file, Key: "keyboard", Msg: "must be a mapping of screen to actions"}}
	}
	var errs Errors
	out := keyOverrides{}
	for i := 0; i < len(n.Content); i += 2 {
		screen := n.Content[i].Value
		sv := n.Content[i+1]
		skey := "keyboard." + screen
		if sv.Tag == "!!null" {
			continue
		}
		if sv.Kind != yaml.MappingNode {
			errs = append(errs, &Error{File: file, Key: skey, Msg: "must be a mapping of action to key"})
			continue
		}
		if out[keymap.Screen(screen)] == nil {
			out[keymap.Screen(screen)] = map[string][]string{}
		}
		for j := 0; j < len(sv.Content); j += 2 {
			action := sv.Content[j].Value
			var v any
			if err := sv.Content[j+1].Decode(&v); err != nil {
				errs = append(errs, &Error{File: file, Key: skey + "." + action, Msg: err.Error()})
				continue
			}
			keys, err := keymap.ParseKeys(v)
			if err != nil {
				errs = append(errs, &Error{File: file, Key: skey + "." + action, Msg: err.Error()})
				continue
			}
			out[keymap.Screen(screen)][action] = keys
		}
	}
	return out, errs
}

// loadLocalKeyboard reads LocalConfigPath from fsys. A missing file gives
// nothing and no error; a symlink or any top-level key but keyboard is one.
func loadLocalKeyboard(fsys fs.FS) (keyOverrides, Errors) {
	if info, err := fs.Lstat(fsys, LocalConfigPath); err != nil {
		return nil, nil
	} else if !info.Mode().IsRegular() {
		return nil, Errors{{File: LocalConfigPath, Msg: "must be a regular file, not a symlink or directory"}}
	}
	data, err := fs.ReadFile(fsys, LocalConfigPath)
	if err != nil {
		return nil, Errors{{File: LocalConfigPath, Msg: err.Error()}}
	}
	var doc yaml.Node
	if err := yaml.Unmarshal(data, &doc); err != nil {
		return nil, Errors{{File: LocalConfigPath, Msg: fmt.Sprintf("invalid YAML: %v", err)}}
	}
	if doc.Kind == yaml.DocumentNode {
		if len(doc.Content) == 0 {
			return nil, nil
		}
		doc = *doc.Content[0]
	}
	if doc.Kind == 0 || doc.Tag == "!!null" {
		return nil, nil
	}
	if doc.Kind != yaml.MappingNode {
		return nil, Errors{{File: LocalConfigPath, Msg: "top level must be a mapping with only a keyboard: key"}}
	}
	var errs Errors
	var kb keyOverrides
	for i := 0; i < len(doc.Content); i += 2 {
		name := doc.Content[i].Value
		if name != "keyboard" {
			errs = append(errs, &Error{File: LocalConfigPath, Key: name, Msg: "only keyboard: is allowed in this file"})
			continue
		}
		var e Errors
		kb, e = parseKeyboard(doc.Content[i+1], LocalConfigPath)
		errs = append(errs, e...)
	}
	return kb, errs
}

// mergeKeyboard merges per action: local wins over repo. Defaults fill in
// inside keymap.
func mergeKeyboard(repo, local keyOverrides) keyOverrides {
	out := keyOverrides{}
	for _, src := range []keyOverrides{repo, local} {
		for s, acts := range src {
			if out[s] == nil {
				out[s] = map[string][]string{}
			}
			for a, keys := range acts {
				out[s][a] = keys
			}
		}
	}
	return out
}

// buildKeyboard validates the repo map alone, then the merged one, and sets
// res.Keyboard. Problems in the merged map are attributed to the local file
// when it contributed keys.
func buildKeyboard(res *Resolved, repo, local keyOverrides, cfgPath string) Errors {
	var errs Errors
	if _, kerrs := keymap.NewKeyMapAll(repo); len(kerrs) > 0 {
		errs = append(errs, keyErrors(kerrs, cfgPath)...)
		local = nil
	}
	merged := mergeKeyboard(repo, local)
	km, kerrs := keymap.NewKeyMapAll(merged)
	if len(kerrs) > 0 {
		if len(errs) == 0 {
			file := cfgPath
			if len(local) > 0 {
				file = LocalConfigPath
			}
			errs = append(errs, keyErrors(kerrs, file)...)
		}
		km, _ = keymap.NewKeyMapAll(nil)
	}
	res.Keyboard = km
	res.localKeys = local
	return errs
}

// KeySource says where an action's effective keys come from.
type KeySource string

// The sources of a key binding, in rising precedence.
const (
	KeySourceDefault KeySource = "default"
	KeySourceRepo    KeySource = "repo"
	KeySourceLocal   KeySource = "local"
)

// KeySource reports whether the effective keys of an action are the built-in
// default, set by .ard/config.yaml, or set by .ard/config.local.yaml.
func (r *Resolved) KeySource(screen keymap.Screen, action string) KeySource {
	if _, ok := r.localKeys[screen][action]; ok {
		return KeySourceLocal
	}
	if _, ok := r.repoKeys[screen][action]; ok {
		return KeySourceRepo
	}
	return KeySourceDefault
}

// keyErrors turns keymap errors ("keyboard.a.b: msg") into *Error values.
func keyErrors(kerrs []error, file string) Errors {
	var out Errors
	for _, e := range kerrs {
		key, msg, ok := strings.Cut(e.Error(), ": ")
		if !ok {
			key, msg = "keyboard", e.Error()
		}
		out = append(out, &Error{File: file, Key: key, Msg: msg})
	}
	return out
}

// ApplyLocalKeyboard reads <localRoot>/.ard/config.local.yaml, merges it
// over the repo's keyboard block and replaces res.Keyboard. Callers that load
// from a snapshot (which never holds the local file) use it with the
// operator's checkout. An empty localRoot does nothing.
func ApplyLocalKeyboard(res *Resolved, localRoot string) error {
	if localRoot == "" {
		return nil
	}
	local, errs := loadLocalKeyboard(osDirFS(localRoot))
	if len(errs) == 0 {
		errs = buildKeyboard(res, res.repoKeys, local, ".ard/config.yaml")
	}
	if len(errs) > 0 {
		return errs
	}
	return nil
}
