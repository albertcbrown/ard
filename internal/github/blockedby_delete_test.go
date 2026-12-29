package github

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestDeleteBlockedBy(t *testing.T) {
	s := newStubAPI(t, map[string]http.HandlerFunc{
		"GET /repos/o/r/issues/4":                                 respond(200, `{"number":4,"id":9001,"state":"open"}`),
		"DELETE /repos/o/r/issues/7/dependencies/blocked_by/9001": respond(200, `{"number":4}`),
		"GET /repos/o/r/issues/5":                                 respond(200, `{"number":5,"id":9002,"state":"open"}`),
		"DELETE /repos/o/r/issues/8/dependencies/blocked_by/9002": respond(404, `{"message":"Not Found"}`),
		"GET /repos/o/r/issues/6":                                 respond(200, `{"number":6,"id":9003,"state":"open"}`),
		"DELETE /repos/o/r/issues/9/dependencies/blocked_by/9003": respond(500, `{"message":"boom"}`),
	})
	h := newTestHTTP(t, s, nil)
	if err := h.DeleteBlockedBy(context.Background(), 7, 4); err != nil {
		t.Fatal(err)
	}
	reqs := s.requests()
	if last := reqs[len(reqs)-1]; last.Method != "DELETE" || last.Path != "/repos/o/r/issues/7/dependencies/blocked_by/9001" {
		t.Fatalf("request = %+v", last)
	}
	if err := h.DeleteBlockedBy(context.Background(), 8, 5); err != nil {
		t.Fatalf("404 is success, got %v", err)
	}
	if err := h.DeleteBlockedBy(context.Background(), 9, 6); err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("500 err = %v", err)
	}
}
