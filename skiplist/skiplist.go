// Package skiplist implements functions for having concurrent operations on
// accessing structures in the owlDB system.
package skiplist

import (
	"cmp"
	"context"
	"math/rand"
	"sync"
	"sync/atomic"
)

// Pair is a key-value pair
type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// UpdateCheck is a function that is called when an upsert operation is performed
// It is used to generate a new value for the key
type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

// node is a node in the skip list
type node[K cmp.Ordered, V any] struct {
	mtx         sync.Mutex
	key         K
	value       atomic.Value
	next        []*atomic.Pointer[node[K, V]]
	level       int
	marked      atomic.Bool
	fullyLinked atomic.Bool
}

// SkipList is a concurrent skip list data structure
type SkipList[K cmp.Ordered, V any] struct {
	head        *node[K, V]
	maxLevel    int
	probability float64
}

// NewSkipList creates a new skip list
func NewSkipList[K cmp.Ordered, V any](maxLevel int, probability float64) *SkipList[K, V] {
	// Default values
	if maxLevel <= 0 {
		maxLevel = 16
	}
	if probability <= 0 || probability >= 1 {
		probability = 0.5
	}

	// Create the head node
	head := &node[K, V]{
		next:  make([]*atomic.Pointer[node[K, V]], maxLevel),
		level: maxLevel - 1,
	}

	// Initialize the head node's next pointers
	for i := range head.next {
		var ptr atomic.Pointer[node[K, V]]
		head.next[i] = &ptr
	}

	return &SkipList[K, V]{
		head:        head,
		maxLevel:    maxLevel,
		probability: probability,
	}
}

// randomLevel generates a random level for a new node
func (s *SkipList[K, V]) randomLevel() int {
	level := 0
	for rand.Float64() < s.probability && level < s.maxLevel-1 {
		level++
	}
	return level
}

// find searches for a key in the skip list
func (s *SkipList[K, V]) find(key K, preds, succs []*node[K, V]) (found *node[K, V], foundLevel int) {
	pred := s.head
	foundLevel = -1
	// Search for the key in the skip list
	for level := s.maxLevel - 1; level >= 0; level-- {
		// Get the next node in the current level
		currPtr := pred.next[level]
		curr := currPtr.Load()

		// Find the key in the current level
		for curr != nil && curr.key < key {
			pred = curr
			currPtr = pred.next[level]
			curr = currPtr.Load()
		}

		// Check if the key was found
		if foundLevel == -1 && curr != nil && curr.key == key {
			foundLevel = level
			found = curr
		}

		// Save the predecessor and successor nodes
		preds[level] = pred
		succs[level] = curr
	}
	return found, foundLevel
}

// Upsert inserts or updates a key-value pair in the skip list
func (s *SkipList[K, V]) Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error) {
	// Create the predecessors and successors arrays
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	for {
		// Find the key in the skip list
		found, _ := s.find(key, preds, succs)
		if found != nil && !found.marked.Load() {
			// When the node is fully linked, lock it
			for !found.fullyLinked.Load() {
				continue
			}
			found.mtx.Lock()

			// Get the new value for the key
			newValue, err := check(key, found.value.Load().(V), true)
			if err != nil {
				found.mtx.Unlock()
				return false, err
			}

			// Update the value
			found.value.Store(newValue)
			found.mtx.Unlock()
			return true, nil
		}

		// The key was not found, create a new node
		topLevel := s.randomLevel()
		newNode := s.createNode(key, topLevel, check)
		if newNode == nil {
			return false, err
		}

		// Lock the predecessors and successors
		locked, valid := s.lockPredecessors(preds, succs, topLevel, true)
		if !valid {
			s.unlockPredecessors(locked)
			continue
		}

		// Insert the new node
		for level := 0; level <= topLevel; level++ {
			newNode.next[level].Store(succs[level])
			preds[level].next[level].Store(newNode)
		}
		newNode.fullyLinked.Store(true)

		// Unlock the predecessors
		s.unlockPredecessors(locked)
		return true, nil
	}
}

// Remove removes a key from the skip list
func (s *SkipList[K, V]) Remove(key K) (removedValue V, removed bool) {
	// Create the predecessors and successors
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	isMarked := false
	var victim *node[K, V]
	topLevel := -1

	// Keep trying to remove the key until it is removed
	for {
		// Find the key in the skip list
		foundNode, _ := s.find(key, preds, succs)
		if foundNode == nil || !foundNode.fullyLinked.Load() || foundNode.marked.Load() {
			return removedValue, false
		}

		victim = foundNode
		if !isMarked {
			// Lock the victim node
			topLevel = victim.level
			victim.mtx.Lock()

			// Check if the node is marked
			if victim.marked.Load() {
				victim.mtx.Unlock()
				return removedValue, false
			}

			// Mark the node
			victim.marked.Store(true)
			isMarked = true

		}

		// Lock the predecessors
		lockedPreds, valid := s.lockPredecessors(preds, succs, topLevel, false)
		if !valid {
			s.unlockPredecessors(lockedPreds)
			continue
		}

		// Update the next pointers
		for level := topLevel; level >= 0; level-- {
			preds[level].next[level].Store(victim.next[level].Load())
		}

		// Unlock the predecessors
		victim.mtx.Unlock()
		s.unlockPredecessors(lockedPreds)
		val, _ := victim.value.Load().(V)
		return val, true
	}
}

// Find searches for a key in the skip list
func (s *SkipList[K, V]) Find(key K) (foundValue V, found bool) {
	// Create the predecessors and successors
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	// Find the key in the skip list
	foundNode, _ := s.find(key, preds, succs)
	if foundNode != nil && foundNode.fullyLinked.Load() && !foundNode.marked.Load() {
		val, _ := foundNode.value.Load().(V)
		return val, true
	}
	return foundValue, false
}

// Query searches for keys in the skip list within a range
func (s *SkipList[K, V]) Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error) {
	curr := s.findStartNode(s.head, start)

	// Iterate through the nodes in the range
	for curr != nil && curr.key <= end {
		// Check if the context was cancelled
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// Check if the node is fully linked and not marked
		if curr.fullyLinked.Load() && !curr.marked.Load() {
			val, _ := curr.value.Load().(V)
			results = append(results, Pair[K, V]{Key: curr.key, Value: val})
		}
		curr = curr.next[0].Load()
	}
	return results, nil
}

// findStartNode finds the start node for a range query
func (s *SkipList[K, V]) findStartNode(curr *node[K, V], start K) *node[K, V] {
	// Find the start node in the skip list
	for level := s.maxLevel - 1; level >= 0; level-- {
		nextNode := curr.next[level].Load()
		// Find the start node in the current level
		for nextNode != nil && nextNode.key < start {
			curr = nextNode
			nextNode = curr.next[level].Load()
		}
	}
	return curr.next[0].Load()
}

// createNode creates a new node with the given key and level
func (s *SkipList[K, V]) createNode(key K, topLevel int, check UpdateCheck[K, V]) *node[K, V] {
	// Create a new node
	newNode := &node[K, V]{
		key:   key,
		next:  make([]*atomic.Pointer[node[K, V]], topLevel+1),
		level: topLevel,
	}

	// Initialize the next pointers
	for i := range newNode.next {
		var ptr atomic.Pointer[node[K, V]]
		newNode.next[i] = &ptr
	}

	// Get the new value for the key
	var currVal V
	newValue, err := check(key, currVal, false)
	if err != nil {
		return nil
	}

	// Store the new value
	newNode.value.Store(newValue)
	return newNode
}

// lockPredecessors locks the predecessors of a node
func (s *SkipList[K, V]) lockPredecessors(preds, succs []*node[K, V], topLevel int, upsert bool) ([]*node[K, V], bool) {
	var locked []*node[K, V]
	var prev *node[K, V]
	valid := true

	// if upsert is true, lock the predecessors in descending order
	if upsert {
		// Lock the predecessors in descending order
		for level := topLevel; valid && level >= 0; level-- {
			if preds[level] != prev {
				preds[level].mtx.Lock()
				locked = append(locked, preds[level])
				prev = preds[level]
			}

			// Check if the node is marked or connected
			marked := preds[level].marked.Load() || (succs[level] != nil && succs[level].marked.Load())
			connected := preds[level].next[level].Load() != succs[level]
			valid = !(marked || connected)
		}
		// if upsert is false, lock the predecessors in ascending order
	} else {
		// Lock the predecessors in ascending
		for level := 0; valid && level <= topLevel; level++ {
			if preds[level] != prev {
				preds[level].mtx.Lock()
				locked = append(locked, preds[level])
				prev = preds[level]
			}

			// Check if the node is marked or connected
			marked := preds[level].marked.Load() || (succs[level] != nil && succs[level].marked.Load())
			connected := preds[level].next[level].Load() != succs[level]
			valid = !(marked || connected)
		}
	}
	return locked, valid
}

// unlockPredecessors unlocks the predecessors of a node
func (s *SkipList[K, V]) unlockPredecessors(locked []*node[K, V]) {
	for _, pred := range locked {
		pred.mtx.Unlock()
	}
}
