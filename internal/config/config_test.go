package config

import "testing"

func TestInt(t *testing.T) {
	if value, err := Int("MOCK_TEST_UNSET", 3); value != 3 || err != nil {
		t.Fatalf("got %d, %v", value, err)
	}
	t.Setenv("MOCK_TEST_COUNT", "5")
	if value, err := Int("MOCK_TEST_COUNT", 3); value != 5 || err != nil {
		t.Fatalf("got %d, %v", value, err)
	}
	t.Setenv("MOCK_TEST_COUNT", "invalid")
	if _, err := Int("MOCK_TEST_COUNT", 3); err == nil {
		t.Fatal("expected invalid configuration error")
	}
}
