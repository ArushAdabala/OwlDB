package skiplist

import (
	"cmp"
	"context"
	"math/rand"
	"sync"
	"sync/atomic"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// Pair represents a key-value pair used in the skip list.
type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// UpdateCheck is a function type used for updating values in the skip list.
type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

// node represents a single node in the skip list.
type node[K cmp.Ordered, V any] struct {
	mtx         sync.Mutex
	key         K
	value       atomic.Value
	next        []atomic.Pointer[node[K, V]]
	level       int
	marked      atomic.Bool
	fullyLinked atomic.Bool
}

// SkipList represents the skip list data structure.
type SkipList[K cmp.Ordered, V any] struct {
	head        *node[K, V]
	maxLevel    int
	probability float64
	timestamp   atomic.Int64
}

// NewSkipList creates a new SkipList with the given maximum level and probability.
func NewSkipList[K cmp.Ordered, V any](maxLevel int, probability float64) *SkipList[K, V] {
	if maxLevel <= 0 {
		maxLevel = 16
	}
	if probability <= 0 || probability >= 1 {
		probability = 0.5
	}
	head := &node[K, V]{
		next:  make([]atomic.Pointer[node[K, V]], maxLevel),
		level: maxLevel - 1,
	}

	return &SkipList[K, V]{
		head:        head,
		maxLevel:    maxLevel,
		probability: probability,
		timestamp:   atomic.Int64{},
	}
}

// GetKey returns the key of the Pair.
func (p Pair[K, V]) GetKey() K {
	return p.Key
}

// GetValue returns the value of the Pair.
func (p Pair[K, V]) GetValue() V {
	return p.Value
}

// randomLevel generates a random level for a new node based on the skip list's probability.
func (s *SkipList[K, V]) randomLevel() int {
	level := 0
	for rand.Float64() < s.probability && level < s.maxLevel-1 {
		level++
	}
	return level
}

// find locates the position of the given key in the skip list.
// It returns the found node (if any), and the lists of predecessors and successors.
func (s *SkipList[K, V]) find(key K) (found *node[K, V], predecessors, successors []*node[K, V]) {
	predecessors = make([]*node[K, V], s.maxLevel)
	successors = make([]*node[K, V], s.maxLevel)
	pred := s.head
	for level := s.maxLevel - 1; level >= 0; level-- {
		curr := pred.next[level].Load()
		// Traverse the list at the current level until we find the right position.
		for curr != nil && curr.key < key {
			pred = curr
			curr = pred.next[level].Load()
		}
		// If the current key matches the search key, store the found node.
		if curr != nil && curr.key == key {
			found = curr
		}
		// Store the predecessors and successors for the current level.
		predecessors[level] = pred
		successors[level] = curr
	}
	return found, predecessors, successors
}

// lockPredsDescending locks the predecessors from the given start level down to the end level.
// It returns the list of locked predecessors and a boolean indicating if the operation is valid.
func (s *SkipList[K, V]) lockPredsDescending(predecessors, successors []*node[K, V], startLevel, endLevel int) (lockedPreds []*node[K, V], valid bool) {
	var prevPred *node[K, V]
	valid = true
	for level := startLevel; valid && level >= endLevel; level-- {
		// Lock the predecessor if it has not been previously locked.
		if predecessors[level] != prevPred {
			predecessors[level].mtx.Lock()
			lockedPreds = append(lockedPreds, predecessors[level])
			prevPred = predecessors[level]
		}
		// Check if the node is marked or if the connection is broken.
		marked := predecessors[level].marked.Load() || (successors[level] != nil && successors[level].marked.Load())
		connected := predecessors[level].next[level].Load() != successors[level]
		valid = !(marked || connected)
		if !valid {
			break
		}
	}
	return lockedPreds, valid
}

// lockPredsAscending locks the predecessors from the given start level up to the end level for the victim node.
// It returns the list of locked predecessors and a boolean indicating if the operation is valid.
func (s *SkipList[K, V]) lockPredsAscending(predecessors []*node[K, V], startLevel, endLevel int, victim *node[K, V]) (lockedPreds []*node[K, V], valid bool) {
	var prevPred *node[K, V]
	valid = true
	for level := startLevel; valid && level <= endLevel; level++ {
		// Lock the predecessor if it has not been previously locked.
		if predecessors[level] != prevPred {
			predecessors[level].mtx.Lock()
			lockedPreds = append(lockedPreds, predecessors[level])
			prevPred = predecessors[level]
		}
		// Check if the node is marked or if the connection is broken.
		marked := predecessors[level].marked.Load()
		connected := predecessors[level].next[level].Load() != victim
		valid = !(marked || connected)
		if !valid {
			break
		}
	}
	return lockedPreds, valid
}

// unlockPreds unlocks all the locked predecessors.
func (s *SkipList[K, V]) unlockPreds(lockedPreds []*node[K, V]) {
	for _, pred := range lockedPreds {
		pred.mtx.Unlock()
	}
}

// Upsert inserts or updates a node with the given key in the skip list.
// The update is controlled by the UpdateCheck function.
func (s *SkipList[K, V]) Upsert(key K, check skiplistInterface.UpdateCheck[K, V]) (updated bool, err error) {
	for {
		foundNode, predecessors, successors := s.find(key)
		// If the node is found and is fully linked, update its value.
		if foundNode != nil && foundNode.fullyLinked.Load() && !foundNode.marked.Load() {
			foundNode.mtx.Lock()
			defer foundNode.mtx.Unlock()

			currValue, _ := foundNode.value.Load().(V)
			newValue, err := check(key, currValue, true)
			if err != nil {
				return false, err
			}
			// Store the new value in the found node.
			foundNode.value.Store(newValue)
			return true, nil
		}

		// Create a new node with a random level.
		topLevel := s.randomLevel()
		newNode := &node[K, V]{
			key:   key,
			next:  make([]atomic.Pointer[node[K, V]], topLevel+1),
			level: topLevel,
		}

		// Get the new value for the new node.
		var def V
		new, err := check(key, def, false)
		if err != nil {
			return false, err
		}
		newNode.value.Store(new)

		// Lock the predecessors before inserting the new node.
		locked, valid := s.lockPredsDescending(predecessors, successors, topLevel, 0)
		if !valid {
			s.unlockPreds(locked)
			continue
		}

		// Insert the new node by updating the pointers.
		for level := 0; level <= topLevel; level++ {
			newNode.next[level].Store(successors[level])
			predecessors[level].next[level].Store(newNode)
		}
		newNode.fullyLinked.Store(true)

		// Unlock the predecessors after the insertion is complete.
		s.unlockPreds(locked)
		s.timestamp.Add(1)
		return true, nil
	}
}

// Remove deletes a node with the given key from the skip list.
// It returns the value of the removed node if found.
func (s *SkipList[K, V]) Remove(key K) (removedValue V, removed bool) {
	var victim *node[K, V]
	isMarked := false
	for {
		foundNode, predecessors, _ := s.find(key)
		// If the node is not found or is not fully linked, return false.
		if foundNode == nil || !foundNode.fullyLinked.Load() || foundNode.marked.Load() {
			return removedValue, false
		}

		// Mark the node for removal if it has not been marked yet.
		if !isMarked {
			victim = foundNode
			topLevel := victim.level
			victim.mtx.Lock()
			if victim.marked.Load() {
				victim.mtx.Unlock()
				return removedValue, false
			}
			victim.marked.Store(true)
			isMarked = true

			// Lock the predecessors before removing the victim node.
			locked, valid := s.lockPredsAscending(predecessors, 0, topLevel, victim)
			if !valid {
				s.unlockPreds(locked)
				victim.mtx.Unlock()
				continue
			}

			// Update the pointers to remove the victim node.
			for level := 0; level <= topLevel; level++ {
				predecessors[level].next[level].Store(victim.next[level].Load())
			}

			victim.mtx.Unlock()
			s.unlockPreds(locked)

			// Return the value of the removed node.
			val, _ := victim.value.Load().(V)
			s.timestamp.Add(1)
			return val, true
		}
	}
}

// Find searches for a node with the given key in the skip list.
// It returns the value if the node is found.
func (s *SkipList[K, V]) Find(key K) (foundValue V, found bool) {
	foundNode, _, _ := s.find(key)
	// If the node is found and is fully linked, return its value.
	if foundNode != nil && foundNode.fullyLinked.Load() && !foundNode.marked.Load() {
		val, _ := foundNode.value.Load().(V)
		return val, true
	}
	return foundValue, false
}

// Query retrieves all key-value pairs within the specified range [start, end].
// It ensures a consistent view by checking the timestamp before and after the query.
// If the timestamp changes, it restarts the query process.
func (s *SkipList[K, V]) Query(ctx context.Context, start K, end K) (results []skiplistInterface.Pair[K, V], err error) {
	for {
		// Check if the context is canceled before starting the query.
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}

		// Read the timestamp at the beginning.
		initialTimestamp := s.timestamp.Load()

		var tempResults []skiplistInterface.Pair[K, V]

		curr := s.head
		// Traverse from the highest level to find the start key.
		for level := s.maxLevel - 1; level >= 0; level-- {
			nextNode := curr.next[level].Load()
			for nextNode != nil && nextNode.key < start {
				curr = nextNode
				nextNode = curr.next[level].Load()
			}
		}

		// Collect nodes within the range [start, end].
		curr = curr.next[0].Load()
		for curr != nil && curr.key <= end {
			// If the context is canceled, return an error.
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			// If the current node is fully linked and not marked, add it to the results.
			if curr.fullyLinked.Load() && !curr.marked.Load() {
				val, _ := curr.value.Load().(V)
				tempResults = append(tempResults, Pair[K, V]{Key: curr.key, Value: val})
			}
			curr = curr.next[0].Load()
		}

		// Read the timestamp at the end.
		finalTimestamp := s.timestamp.Load()

		// If the timestamp hasn't changed, return the results.
		if initialTimestamp == finalTimestamp {
			return tempResults, nil
		}

		// If the timestamp has changed, restart the query.
	}
}

// SkipListFactory is a factory for creating SkipList instances.
type SkipListFactory[K cmp.Ordered, V any] struct{}

// CreateSkipList creates a new SkipList instance with the specified parameters.
func (f *SkipListFactory[K, V]) CreateSkipList(maxLevel int, p float64) skiplistInterface.DBIndex[K, V] {
	return NewSkipList[K, V](maxLevel, p)
}

// NewFactory returns a new SkipListFactory instance.
func NewFactory[K cmp.Ordered, V any]() skiplistInterface.SkipListFactory[K, V] {
	return &SkipListFactory[K, V]{}
}
