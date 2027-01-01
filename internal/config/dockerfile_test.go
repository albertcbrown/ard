package config

import "testing"

func TestDockerfileNeedsAgentImage(t *testing.T) {
	for _, c := range []struct {
		name, src string
		want      bool
	}{
		{"braced", "FROM ${AGENT_IMAGE}\n", true},
		{"lower plain", "from $AGENT_IMAGE\n", true},
		{"flag and alias", "FROM --platform=x ${AGENT_IMAGE} AS a\n", true},
		{"continuation", "FROM \\\n  ${AGENT_IMAGE}\n", true},
		{"comment", "# FROM ${AGENT_IMAGE}\nFROM golang\n", false},
		{"fallback", "FROM ${AGENT_IMAGE:-x}\n", false},
		{"global default", "ARG AGENT_IMAGE=x\nFROM ${AGENT_IMAGE}\n", true},
		{"plain", "FROM golang\n", false},
		{"empty", "", false},
	} {
		if got := dockerfileNeedsAgentImage([]byte(c.src)); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
