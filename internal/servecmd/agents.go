package servecmd

import (
	"github.com/albertcbrown/ard/internal/agent"
	"github.com/albertcbrown/ard/internal/agent/claude"
	"github.com/albertcbrown/ard/internal/agent/kimi"
)

// newAgentRegistry is the one place the controller's adapters are listed.
func newAgentRegistry() *agent.Registry {
	reg, err := agent.NewRegistry(claude.New(claude.Options{}), kimi.New(kimi.Options{}))
	if err != nil {
		panic(err) // a duplicate adapter name is a programming error
	}
	return reg
}
