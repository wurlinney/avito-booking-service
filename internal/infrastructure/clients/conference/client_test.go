package conference

import (
	"context"
	"strings"
	"testing"
)

func TestNewMockClient(t *testing.T) {
	client := NewMockClient()
	if client == nil {
		t.Fatal("NewMockClient returned nil")
	}
}

func TestCreateLink_ReturnsValidLink(t *testing.T) {
	client := NewMockClient()
	ctx := context.Background()

	var link string
	var err error
	for i := 0; i < 50; i++ {
		link, err = client.CreateLink(ctx)
		if err == nil {
			break
		}
	}

	if err != nil {
		t.Fatal("CreateLink failed 50 times in a row - extremely unlikely")
	}

	if !strings.HasPrefix(link, "https://meet.example.com/") {
		t.Errorf("link should start with https://meet.example.com/, got %q", link)
	}

	parts := strings.Split(link, "/")
	id := parts[len(parts)-1]
	if len(id) != 10 {
		t.Errorf("link ID should be 10 chars, got %d: %q", len(id), id)
	}
}

func TestCreateLink_CanReturnError(t *testing.T) {
	client := NewMockClient()
	ctx := context.Background()

	var gotError bool
	for i := 0; i < 200; i++ {
		_, err := client.CreateLink(ctx)
		if err != nil {
			gotError = true
			if !strings.Contains(err.Error(), "conference service unavailable") {
				t.Errorf("unexpected error message: %v", err)
			}
			break
		}
	}

	if !gotError {
		t.Log("warning: no error in 200 attempts (10% chance each) - possible but unlikely")
	}
}

func TestRandomID(t *testing.T) {
	id := randomID()
	if len(id) != 10 {
		t.Errorf("randomID length: got %d, want 10", len(id))
	}

	const validChars = "abcdefghijklmnopqrstuvwxyz0123456789"
	for _, c := range id {
		if !strings.ContainsRune(validChars, c) {
			t.Errorf("randomID contains invalid char: %c", c)
		}
	}

	id2 := randomID()
	if id == id2 {
		t.Log("warning: two randomID calls returned the same value")
	}
}
