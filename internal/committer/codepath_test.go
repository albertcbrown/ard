package committer

import (
	"strings"
	"testing"
)

func TestCheckCodePath(t *testing.T) {
	refused := []string{
		".github/workflows/ci.yml", ".github/CODEOWNERS", ".GitHub/x",
		".ard/config.yaml", ".ard/PRODUCT.md", ".ard/VISION.md", ".ard/TECH_STACK.md", ".ard/workers/engineer/prompt.txt", ".ard/agents/main/prompt.txt", ".ard/agents/main/rules.md", ".ard/12/worker-engineer.md", ".ARD/Config.yaml",
		".ard-input/12/issue.md", "a/.git/hooks/x", "a/.GIT/x", ".gitmodules", "sub/.gitmodules", ".gitattributes", "sub/.gitattributes", "a/.GitAttributes",
		".", "..", "../x", "a/../../x", "../../etc/passwd", ".git\u200c/x", ".github\u200b/x", "a\ufffd", "./a", "a//b", "/abs", "a\\b", "a\x01b", "", ".github", ".ard",
		// secret-shaped
		".env", "config/.env.prod", "certs/server.pem", "id_ed25519.pub", ".aws/credentials",
		"x/.docker/config.json", "service-account-prod.json", "a/.NPMRC", "k.p12",
	}
	for _, p := range refused {
		if err := CheckCodePath(12, p); err == nil {
			t.Errorf("%q accepted", p)
		}
	}
	allowed := []string{
		".env.example", "src/env.go", "docs/github/x.md", "docs/.github/x",
		"internal/redact/rules.go", "keys.go", "service-account.go", "a.txt", "dir/.gitignore", ".gitattributes.md", "docs/gitattributes.txt",
	}
	for _, p := range allowed {
		if err := CheckCodePath(12, p); err != nil {
			t.Errorf("%q refused: %v", p, err)
		}
	}
}

func TestCheckCodePathLocalConfig(t *testing.T) {
	for _, p := range []string{".ard/config.local.yaml", ".ARD/Config.Local.yaml"} {
		err := CheckCodePath(12, p)
		if err == nil || !strings.Contains(err.Error(), "never checked in") {
			t.Errorf("%q: err = %v", p, err)
		}
	}
	// Neither the issue-directory guard nor the init guard lets it through.
	if err := CheckPath(12, ".ard/config.local.yaml"); err == nil {
		t.Error("CheckPath accepted the local config")
	}
	if err := CheckInitPath(".ard/config.local.yaml"); err == nil {
		t.Error("CheckInitPath accepted the local config")
	}
}

func TestSecretShaped(t *testing.T) {
	tests := []struct {
		path string
		want bool
	}{
		{".env", true}, {".ENV", true}, {".env.local", true},
		{".env.example", false}, {".env.sample", false}, {".env.template", false},
		{"id_rsa", true}, {"id_ed25519.pub", true},
		{"service-account-prod.json", true}, {"service-account.txt", false},
		{"a/b/server.pem", true}, {"keys/x.p12", true},
		{"home/.aws/credentials", true}, {".docker/config.json", true},
		{"docker/config.json", false}, {"credentials.json", true},
		{"main.go", false}, {"README.md", false}, {"environment.go", false},
	}
	for _, tt := range tests {
		if got := SecretShaped(tt.path); got != tt.want {
			t.Errorf("SecretShaped(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}
