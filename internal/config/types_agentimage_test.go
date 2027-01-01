package config

import "testing"

func TestAgentImageUnrunnable(t *testing.T) {
	roles := []Role{
		{Kind: KindReviewer, Name: "b", NeedsAgentImage: true},
		{Kind: KindScanner, Name: "a", NeedsAgentImage: true},
		{Kind: KindReviewer, Name: "c"},
	}
	r := &Resolved{Executor: "local", Roles: roles}
	got := r.AgentImageUnrunnable(false)
	if len(got) != 2 || got[0].Name != "a" || got[1].Name != "b" {
		t.Fatalf("got %+v", got)
	}
	if r.AgentImageUnrunnable(true) != nil {
		t.Error("image set: want none")
	}
	if (&Resolved{Executor: "k8s", Roles: roles}).AgentImageUnrunnable(false) != nil {
		t.Error("k8s: want none")
	}
	f := r.WithoutAgentImageRoles(false)
	if len(f.Roles) != 1 || len(f.Skipped) != 2 || len(r.Roles) != 3 || r.Skipped != nil {
		t.Errorf("filtered %+v, receiver %+v", f, r)
	}
	if r.WithoutAgentImageRoles(true) != r {
		t.Error("nothing to skip: want the receiver")
	}
}
