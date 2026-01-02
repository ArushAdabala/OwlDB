package skiplist

import (
	"context"
	"fmt"
	"math/rand"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestConcurrentAddAndRemoveSameKeys(t *testing.T) {
	sl := NewSkipList[int, string](16, 0.5)
	var wg sync.WaitGroup
	numGoroutines := 50
	numKeys := 100

	keys := make([]int, numKeys)
	for i := 0; i < numKeys; i++ {
		keys[i] = i
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for _, key := range keys {
				value := fmt.Sprintf("value_%d", key)
				_, err := sl.Upsert(key, func(k int, currValue string, exists bool) (string, error) {
					return value, nil
				})
				if err != nil {
					t.Errorf("Goroutine %d: Upsert error for key %d: %v", id, key, err)
				}
			}
		}(i)
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for _, key := range keys {
				_, _ = sl.Remove(key)
			}
		}(i)
	}

	wg.Wait()

	for _, key := range keys {
		_, found := sl.Find(key)
		if found {
			t.Errorf("Key %d should not be found after concurrent add and remove operations", key)
		}
	}
}

func TestAddRemoveAddSameKey(t *testing.T) {
	sl := NewSkipList[string, int](16, 0.5)
	key := "test_key"

	_, err := sl.Upsert(key, func(k string, currValue int, exists bool) (int, error) {
		return 1, nil
	})
	if err != nil {
		t.Fatalf("First Upsert error: %v", err)
	}

	removedValue, removed := sl.Remove(key)
	if !removed || removedValue != 1 {
		t.Fatalf("Failed to remove key %s", key)
	}

	_, found := sl.Find(key)
	if found {
		t.Fatalf("Key %s should not be found after removal", key)
	}

	_, err = sl.Upsert(key, func(k string, currValue int, exists bool) (int, error) {
		return 2, nil
	})
	if err != nil {
		t.Fatalf("Second Upsert error: %v", err)
	}

	value, found := sl.Find(key)
	if !found || value != 2 {
		t.Fatalf("Expected value 2 for key %s, got %d", key, value)
	}
}

func TestConcurrentAddRemoveAddSameKey(t *testing.T) {
	sl := NewSkipList[int, string](16, 0.5)
	key := 42
	var wg sync.WaitGroup
	numIterations := 100

	for i := 0; i < numIterations; i++ {
		wg.Add(3)

		go func(i int) {
			defer wg.Done()
			value := fmt.Sprintf("value_add_%d", i)
			_, err := sl.Upsert(key, func(k int, currValue string, exists bool) (string, error) {
				return value, nil
			})
			if err != nil {
				t.Errorf("Upsert error at iteration %d: %v", i, err)
			}
		}(i)

		go func(i int) {
			defer wg.Done()
			_, _ = sl.Remove(key)
		}(i)

		go func(i int) {
			defer wg.Done()
			value := fmt.Sprintf("value_readd_%d", i)
			time.Sleep(time.Millisecond)
			_, err := sl.Upsert(key, func(k int, currValue string, exists bool) (string, error) {
				return value, nil
			})
			if err != nil {
				t.Errorf("Re-Upsert error at iteration %d: %v", i, err)
			}
		}(i)
	}

	wg.Wait()

	value, found := sl.Find(key)
	if found {
		t.Logf("Key %d final value: %s", key, value)
	} else {
		t.Errorf("Key %d should be present after operations", key)
	}
}

func TestQueryAfterConcurrentOperations(t *testing.T) {
	sl := NewSkipList[int, int](16, 0.5)
	var wg sync.WaitGroup
	numKeys := 1000
	numGoroutines := 50

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			for j := 0; j < numKeys; j++ {
				key := r.Intn(numKeys)
				op := r.Intn(3)
				switch op {
				case 0:
					_, err := sl.Upsert(key, func(k int, currValue int, exists bool) (int, error) {
						return id, nil
					})
					if err != nil {
						t.Errorf("Goroutine %d: Upsert error for key %d: %v", id, key, err)
					}
				case 1:
					_, _ = sl.Remove(key)
				case 2:
					_, _ = sl.Find(key)
				}
			}
		}(i)
	}

	wg.Wait()

	ctx := context.Background()
	startKey := 0
	endKey := numKeys - 1
	results, err := sl.Query(ctx, startKey, endKey)
	if err != nil {
		t.Fatalf("Query error: %v", err)
	}

	for _, pair := range results {
		if pair.GetKey() < startKey || pair.GetKey() > endKey {
			t.Errorf("Key %d out of query range [%d, %d]", pair.GetKey(), startKey, endKey)
		}
	}

	t.Logf("Query returned %d results after concurrent operations", len(results))
}

func TestAddRemoveAndQuerySameKey(t *testing.T) {
	sl := NewSkipList[string, int](16, 0.5)
	key := "concurrent_key"
	var wg sync.WaitGroup
	numIterations := 100

	done := make(chan struct{})

	go func() {
		for i := 0; i < numIterations; i++ {
			_, err := sl.Upsert(key, func(k string, currValue int, exists bool) (int, error) {
				return i, nil
			})
			if err != nil {
				t.Errorf("Upsert error at iteration %d: %v", i, err)
			}
			time.Sleep(time.Millisecond)
			_, _ = sl.Remove(key)
		}
		close(done)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			select {
			case <-done:
				return
			default:
				ctx := context.Background()
				results, err := sl.Query(ctx, key, key)
				if err != nil {
					t.Errorf("Query error: %v", err)
				}
				if len(results) > 1 {
					t.Errorf("Expected at most 1 result, got %d", len(results))
				}
			}
		}
	}()

	wg.Wait()

	value, found := sl.Find(key)
	if found {
		t.Logf("Key %s final value: %d", key, value)
	} else {
		t.Logf("Key %s not present after operations", key)
	}
}

func TestQueryDuringConcurrentModifications(t *testing.T) {
	sl := NewSkipList[int, string](16, 0.5)
	var wg sync.WaitGroup
	numKeys := 500
	numGoroutines := 10

	for i := 0; i < numKeys; i++ {
		key := i
		value := fmt.Sprintf("initial_value_%d", key)
		_, err := sl.Upsert(key, func(k int, currValue string, exists bool) (string, error) {
			return value, nil
		})
		if err != nil {
			t.Fatalf("Initial Upsert error for key %d: %v", key, err)
		}
	}

	for i := 0; i < numGoroutines; i++ {
		wg.Add(2)
		go func(id int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id)))
			for j := 0; j < numKeys; j++ {
				key := r.Intn(numKeys)
				value := fmt.Sprintf("goroutine_%d_value_%d", id, key)
				_, err := sl.Upsert(key, func(k int, currValue string, exists bool) (string, error) {
					return value, nil
				})
				if err != nil {
					t.Errorf("Goroutine %d: Upsert error for key %d: %v", id, key, err)
				}
				time.Sleep(time.Millisecond)
			}
		}(i)

		go func(id int) {
			defer wg.Done()
			r := rand.New(rand.NewSource(time.Now().UnixNano() + int64(id+numGoroutines)))
			for j := 0; j < numKeys; j++ {
				key := r.Intn(numKeys)
				_, _ = sl.Remove(key)
				time.Sleep(time.Millisecond)
			}
		}(i)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var queryWg sync.WaitGroup
	queryWg.Add(1)
	go func() {
		defer queryWg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			default:
				results, err := sl.Query(context.Background(), 0, numKeys-1)
				if err != nil {
					t.Errorf("Query error during modifications: %v", err)
				} else {
					t.Logf("Query returned %d results during modifications", len(results))
				}
				time.Sleep(100 * time.Millisecond)
			}
		}
	}()

	wg.Wait()
	queryWg.Wait()

	finalResults, err := sl.Query(context.Background(), 0, numKeys-1)
	if err != nil {
		t.Fatalf("Final query error: %v", err)
	}
	t.Logf("Final query returned %d results", len(finalResults))
}

func TestAddRemoveSameKeyConcurrently(t *testing.T) {
	sl := NewSkipList[int, string](16, 0.5)
	key := 999
	var wg sync.WaitGroup
	numOperations := 1000

	for i := 0; i < numOperations; i++ {
		wg.Add(2)

		go func(i int) {
			defer wg.Done()
			value := "value_" + strconv.Itoa(i)
			_, err := sl.Upsert(key, func(k int, currValue string, exists bool) (string, error) {
				return value, nil
			})
			if err != nil {
				t.Errorf("Upsert error at iteration %d: %v", i, err)
			}
		}(i)

		go func(i int) {
			defer wg.Done()
			_, _ = sl.Remove(key)
		}(i)
	}

	wg.Wait()

	value, found := sl.Find(key)
	if found {
		t.Logf("Key %d final value: %s", key, value)
	} else {
		t.Logf("Key %d not present after operations", key)
	}
}
