package servecmd

import (
	"os"
	"runtime/debug"
	"strings"

	"github.com/albertcbrown/ard/internal/executor/local"
	"github.com/albertcbrown/ard/internal/modelauth"
	"github.com/albertcbrown/ard/internal/snapshot"
)

// configInfo is the static part of the command center's config view. It
// carries names only: the credential variable's name and the auth mode, never
// a value, and paths with the home directory shortened to ~.
func (w *wiring) configInfo() snapshot.Config {
	c := snapshot.Config{
		Repo: w.Repo.String(), Version: w.Version, Revision: buildRevision(),
		ConfigPath: w.shortPath(w.ConfigPath), DryRun: w.DryRun, PauseFile: w.shortPath(w.PausePath),
		AuthMode: authMode(), AuthInUse: w.Model.For("claude").Name,
		ExecutorMode: snapshot.ModeHost, HostReach: local.HostReach(),
	}
	if w.AgentImage != "" {
		c.ExecutorMode = snapshot.ModeDocker
		c.AgentImage, c.AgentDigest = splitImage(w.AgentImage)
		c.HostReach = nil
	}
	return c
}

// authMode is the ARD_AGENT_AUTH mode name; an unknown value reads as auto.
func authMode() string {
	switch m := modelauth.Mode(strings.TrimSpace(os.Getenv(modelauth.EnvMode))); m {
	case modelauth.ModeAPIKey, modelauth.ModeOAuthToken, modelauth.ModeAuto:
		return string(m)
	}
	return string(modelauth.ModeAuto)
}

// splitImage splits an image reference into its name and @sha256: digest.
func splitImage(ref string) (name, digest string) {
	if i := strings.Index(ref, "@"); i >= 0 {
		return ref[:i], ref[i+1:]
	}
	return ref, ""
}

// shortPath shows a path under the home directory as ~/...; "" stays "".
func (w *wiring) shortPath(p string) string {
	if p != "" && w.Home != "" && strings.HasPrefix(p, w.Home+string(os.PathSeparator)) {
		return "~" + p[len(w.Home):]
	}
	return p
}

// buildRevision is the VCS revision the binary was built from, or "".
func buildRevision() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range bi.Settings {
		if s.Key == "vcs.revision" {
			if len(s.Value) > 12 {
				return s.Value[:12]
			}
			return s.Value
		}
	}
	return ""
}
