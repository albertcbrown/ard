package config

import (
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func workerFS(cfg string, workers ...string) fstest.MapFS {
	fsys := fstest.MapFS{".ard/config.yaml": {Data: []byte(cfg)}}
	for _, w := range workers {
		fsys[".ard/workers/"+w+"/prompt.txt"] = &fstest.MapFile{Data: []byte("prompt\n")}
	}
	return fsys
}

func TestWorkerOrder(t *testing.T) {
	ok, err := load(workerFS("workers:\n  order: [a, b]\n", "a", "b"), "/r", ".ard/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(ok.WorkerOrder, []string{"a", "b"}) {
		t.Fatalf("order = %v", ok.WorkerOrder)
	}
	for _, cfg := range []string{"max_pods: 3\n", "workers:\n  order: []\n"} {
		res, err := load(workerFS(cfg, "a"), "/r", ".ard/config.yaml")
		if err != nil || res.WorkerOrder != nil {
			t.Fatalf("%q: order %v err %v", cfg, res.WorkerOrder, err)
		}
	}
	for cfg, want := range map[string]string{
		"workers:\n  order: [a, zz]\n": `workers.order[1]: unknown worker role "zz" (no .ard/workers/zz/ directory)`,
		"workers:\n  order: [a, a]\n":  `workers.order[1]: "a" is listed twice`,
		"workers:\n  other: 1\n":       "workers.other: unknown key (want order)",
	} {
		_, err := load(workerFS(cfg, "a"), "/r", ".ard/config.yaml")
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%q: err %v, want %q", cfg, err, want)
		}
	}
}

func TestWorkerSequence(t *testing.T) {
	r := &Resolved{WorkerOrder: []string{"t", "e"}}
	none := &Resolved{}
	cases := []struct {
		name    string
		r       *Resolved
		lead    []string
		list    bool
		claimed string
		want    []string
	}{
		{"list overrides", r, []string{"e", "t"}, true, "e", []string{"e", "t"}},
		{"text last gives order", r, []string{"e"}, false, "t", []string{"t", "e"}},
		{"text not last", r, []string{"t"}, false, "t", []string{"t"}},
		{"single list", r, []string{"e"}, true, "e", []string{"e"}},
		{"claimed outside", r, []string{"t"}, true, "e", []string{"e"}},
		{"no lead, in order", r, nil, false, "e", []string{"t", "e"}},
		{"no lead, not in order", r, nil, false, "x", []string{"x"}},
		{"no order", none, []string{"e"}, false, "e", []string{"e"}},
	}
	for _, c := range cases {
		if got := c.r.WorkerSequence(c.lead, c.list, c.claimed); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}
