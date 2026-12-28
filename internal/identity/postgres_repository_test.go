package identity

import (
	"regexp"
	"testing"
)

func TestNewUUID(t *testing.T) {
	pattern := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	first, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID() error = %v", err)
	}
	second, err := newUUID()
	if err != nil {
		t.Fatalf("newUUID() second call error = %v", err)
	}
	if !pattern.MatchString(first) {
		t.Fatalf("newUUID() = %q, want RFC 4122 version 4 UUID", first)
	}
	if first == second {
		t.Fatal("newUUID() returned the same value twice")
	}
}
