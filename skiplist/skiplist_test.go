package skiplist

import (
	"context"
	"strconv"
	"testing"
)

func TestSkipList(t *testing.T) {
	skiplist := NewSkipList[int, string](16, 0.5)

	// Test Upsert
	_, err := skiplist.Upsert(1, func(key int, currValue string, exists bool) (string, error) {
		if exists {
			return currValue + "_updated", nil
		}
		return "value_for_" + strconv.Itoa(key), nil
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Test Find
	val, found := skiplist.Find(1)
	if !found || val != "value_for_1" {
		t.Errorf("expected to find key 1 with value 'value_for_1', got: %v", val)
	}

	// Test Remove
	_, removed := skiplist.Remove(1)
	if !removed {
		t.Errorf("expected key 1 to be removed")
	}

	// Test Find after Remove
	_, found = skiplist.Find(1)
	if found {
		t.Errorf("expected key 1 to not be found after removal")
	}

	// Test Upsert multiple values
	for i := 2; i <= 5; i++ {
		_, err := skiplist.Upsert(i, func(key int, currValue string, exists bool) (string, error) {
			return "value_for_" + strconv.Itoa(key), nil
		})
		if err != nil {
			t.Fatalf("unexpected error during upsert: %v", err)
		}
	}

	// Test Query
	results, err := skiplist.Query(context.TODO(), 3, 5)
	if err != nil {
		t.Fatalf("unexpected error during query: %v", err)
	}
	expectedResults := []Pair[int, string]{
		{Key: 3, Value: "value_for_3"},
		{Key: 4, Value: "value_for_4"},
		{Key: 5, Value: "value_for_5"},
	}
	for i, pair := range expectedResults {
		if results[i] != pair {
			t.Errorf("expected %v, got %v", pair, results[i])
		}
	}
}