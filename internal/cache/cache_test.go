package cache

import (
	"testing"
	"time"
)

// All tests run with Client == nil (no Redis in unit test environment).
// The cache package is designed to degrade gracefully when Redis is unavailable.

func TestGetWithNilClientReturnsError(t *testing.T) {
	Client = nil
	var dest string
	err := Get("any-key", &dest)
	if err == nil {
		t.Error("Get with nil client should return an error")
	}
}

func TestSetWithNilClientReturnsNil(t *testing.T) {
	Client = nil
	err := Set("key", "value", time.Minute)
	if err != nil {
		t.Errorf("Set with nil client should silently succeed (no-op), got: %v", err)
	}
}

func TestDeleteWithNilClientReturnsNil(t *testing.T) {
	Client = nil
	err := Delete("key")
	if err != nil {
		t.Errorf("Delete with nil client should silently succeed (no-op), got: %v", err)
	}
}

func TestDeletePatternWithNilClientReturnsNil(t *testing.T) {
	Client = nil
	err := DeletePattern("prefix:*")
	if err != nil {
		t.Errorf("DeletePattern with nil client should silently succeed (no-op), got: %v", err)
	}
}

func TestSetMarshalableTypes(t *testing.T) {
	Client = nil

	cases := []interface{}{
		"string",
		42,
		3.14,
		true,
		map[string]int{"a": 1},
		[]string{"x", "y"},
	}

	for _, v := range cases {
		if err := Set("key", v, time.Second); err != nil {
			t.Errorf("Set(%T) with nil client: unexpected error %v", v, err)
		}
	}
}
