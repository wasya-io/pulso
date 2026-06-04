package uuid

import (
	"regexp"
	"testing"
)

// TestNew は UUID v4 生成の基本動作を検証する
func TestNew(t *testing.T) {
	uuid, err := New()
	if err != nil {
		t.Fatalf("New() returned error: %v", err)
	}

	// UUID v4 の形式を検証: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	// y は 8, 9, a, b のいずれか（バリアントビット 10）
	pattern := `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`
	matched, err := regexp.MatchString(pattern, uuid)
	if err != nil {
		t.Fatalf("regexp.MatchString() returned error: %v", err)
	}
	if !matched {
		t.Errorf("UUID format is invalid: %s", uuid)
	}
}

// TestNewUniqueness は複数回の生成でユニークな UUID が生成されることを検証する
func TestNewUniqueness(t *testing.T) {
	const iterations = 1000
	uuids := make(map[string]bool, iterations)

	for i := 0; i < iterations; i++ {
		uuid, err := New()
		if err != nil {
			t.Fatalf("New() returned error at iteration %d: %v", i, err)
		}

		if uuids[uuid] {
			t.Errorf("Duplicate UUID generated: %s", uuid)
		}
		uuids[uuid] = true
	}

	if len(uuids) != iterations {
		t.Errorf("Expected %d unique UUIDs, got %d", iterations, len(uuids))
	}
}
