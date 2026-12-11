package servecmd

import (
	"fmt"
	"strings"
	"testing"

	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/github"
	"github.com/albertcbrown/ard/internal/modelauth"
	"github.com/albertcbrown/ard/internal/snapshot"
)

func TestConfigInfoHasNoSecret(t *testing.T) {
	// Built at run time so no token-shaped literal sits in the source.
	token := "tok" + strings.Repeat("Zq9", 8)
	t.Setenv("ANTHROPIC_API_KEY", token)
	t.Setenv("CLAUDE_CODE_OAUTH_TOKEN", token)
	t.Setenv(modelauth.EnvMode, "oauth")
	cred, err := modelauth.Resolve(modelauth.ModeOAuthToken, func(a agent.Auth) (string, error) {
		if a == agent.AuthOAuthToken {
			return "CLAUDE_CODE_OAUTH_TOKEN", nil
		}
		return "ANTHROPIC_API_KEY", nil
	}, func(k string) string {
		return map[string]string{"CLAUDE_CODE_OAUTH_TOKEN": token, "ANTHROPIC_API_KEY": token}[k]
	})
	if err != nil {
		t.Fatal(err)
	}
	w := &wiring{Repo: github.Repo{Owner: "o", Name: "r"}, Model: modelauth.Set{"claude": cred}, Home: "/home/u",
		PausePath: "/home/u/.ard/pause/o/r", ConfigPath: "/work/.ard/config.yaml", Version: "1.2.3"}
	c := w.configInfo()
	if dump := fmt.Sprintf("%+v %#v", c, c); strings.Contains(dump, token) {
		t.Fatal("config view holds the token value")
	}
	if c.AuthInUse != "CLAUDE_CODE_OAUTH_TOKEN" || c.AuthMode != "oauth" || c.PauseFile != "~/.ard/pause/o/r" {
		t.Fatalf("config = %+v", c)
	}
	if c.ExecutorMode != snapshot.ModeHost || len(c.HostReach) == 0 {
		t.Fatalf("host mode: %+v", c)
	}
	w.AgentImage = "ghcr.io/x/agent@sha256:abc"
	c = w.configInfo()
	if c.ExecutorMode != snapshot.ModeDocker || c.AgentImage != "ghcr.io/x/agent" || c.AgentDigest != "sha256:abc" || len(c.HostReach) != 0 {
		t.Fatalf("docker mode: %+v", c)
	}
}
