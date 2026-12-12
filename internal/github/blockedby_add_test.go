package github

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestAddBlockedBy(t *testing.T) {
	s := newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/issues/4":                          respond(200, `{"number":4,"id":9001,"state":"open"}`),
		"POST /repos/o/r/issues/7/dependencies/blocked_by": respond(201, `{"number":4}`),
		"GET /repos/o/r/issues/5":                          respond(200, `{"number":5,"id":9002,"state":"open"}`),
		"POST /repos/o/r/issues/8/dependencies/blocked_by": respond(404, `{"message":"Not Found"}`),
	})
	h := newTestHTTP(t, s, nil)
	if err := h.AddBlockedBy(context.Background(), 7, 4); err != nil {
		t.Fatal(err)
	}
	reqs := s.requests()
	last := reqs[len(reqs)-1]
	if last.Method != "POST" || last.Path != "/repos/o/r/issues/7/dependencies/blocked_by" || last.Body != `{"issue_id":9001}`+"\n" && last.Body != `{"issue_id":9001}` {
		t.Fatalf("request = %+v", last)
	}
	if err := h.AddBlockedBy(context.Background(), 8, 5); !errors.Is(err, ErrNotFound) {
		t.Fatalf("404 err = %v", err)
	}
}
