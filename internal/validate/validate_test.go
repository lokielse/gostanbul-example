package validate

import (
	"slices"
	"testing"
)

func TestURL(t *testing.T) {
	got, err := URL("  HTTPS://Go.DEV/doc ")
	if err != nil || got != "https://go.dev/doc" {
		t.Fatalf("URL = %q, %v", got, err)
	}
	for _, bad := range []string{"ftp://example.com", "/relative"} {
		if _, err := URL(bad); err != ErrURL {
			t.Errorf("URL(%q) err = %v, want ErrURL", bad, err)
		}
	}
}

func TestTitle(t *testing.T) {
	if got, err := Title("  The Go Blog "); err != nil || got != "The Go Blog" {
		t.Fatalf("Title = %q, %v", got, err)
	}
	if _, err := Title("   "); err != ErrTitle {
		t.Fatalf("empty title err = %v", err)
	}
}

func TestTags(t *testing.T) {
	got, err := Tags([]string{"Go", "go", " testing ", ""})
	if err != nil || !slices.Equal(got, []string{"go", "testing"}) {
		t.Fatalf("Tags = %v, %v", got, err)
	}
}
