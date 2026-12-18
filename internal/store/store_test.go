package store

import (
	"encoding/json"
	"testing"
)

func TestCreateAndGet(t *testing.T) {
	s := New()
	b, err := s.Create(Bookmark{URL: "https://go.dev", Title: "Go", Visibility: Public})
	if err != nil || b.ID != 1 {
		t.Fatalf("Create = %+v, %v", b, err)
	}
	if _, err := s.Create(Bookmark{URL: "https://go.dev"}); err != ErrDuplicate {
		t.Fatalf("duplicate err = %v", err)
	}
	got, err := s.Get(1)
	if err != nil || got.Title != "Go" {
		t.Fatalf("Get = %+v, %v", got, err)
	}
}

func TestListByTag(t *testing.T) {
	s := New()
	s.Create(Bookmark{URL: "https://go.dev", Tags: []string{"go"}})
	if got := s.List("go"); len(got) != 1 {
		t.Fatalf("List(go) = %v", got)
	}
}

func TestVisibilityJSON(t *testing.T) {
	b, _ := json.Marshal(Bookmark{Visibility: Public})
	var back Bookmark
	if err := json.Unmarshal(b, &back); err != nil || back.Visibility != Public {
		t.Fatalf("round trip = %+v, %v (%s)", back, err, b)
	}
}
