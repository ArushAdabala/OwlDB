package skiplist

import (
	"cmp"
	"context"
	"math/rand"
	"sync"
	"sync/atomic"
)

// Pair represents a key-value pair.
type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// UpdateCheck is a function used in Upsert to decide how to update or insert a value.
type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

// Node represents a node in the skip list.
type node[K cmp.Ordered, V any] struct {
	mtx sync.Mutex

	key   K
	value atomic.Value // holds V

	next  []*atomic.Pointer[node[K, V]]
	level int

	// Atomic flags for marking and fully linked status.
	marked      atomic.Bool
	fullyLinked atomic.Bool
}

// SkipList represents the skip list.
type SkipList[K cmp.Ordered, V any] struct {
	head        *node[K, V]
	maxLevel    int
	probability float64
}

// NewSkipList creates a new SkipList.
func NewSkipList[K cmp.Ordered, V any](maxLevel int, probability float64) *SkipList[K, V] {
	if maxLevel <= 0 {
		maxLevel = 16 // default max level
	}
	if probability <= 0 || probability >= 1 {
		probability = 0.5 // default probability
	}
	head := &node[K, V]{
		next:  make([]*atomic.Pointer[node[K, V]], maxLevel),
		level: maxLevel - 1,
	}
	// Initialize the next pointers in head.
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

// randomLevel generates a random level for a new node.
func (s *SkipList[K, V]) randomLevel() int {
	level := 0
	for rand.Float64() < s.probability && level < s.maxLevel-1 {
		level++
	}
	return level
}

// findNode finds a node and its predecessors and successors.
func (s *SkipList[K, V]) findNode(key K, preds, succs []*node[K, V]) (found *node[K, V], foundLevel int) {
	pred := s.head
	foundLevel = -1
	for level := s.maxLevel - 1; level >= 0; level-- {
		currPtr := pred.next[level]
		curr := currPtr.Load()
		for curr != nil && curr.key < key {
			pred = curr
			currPtr = pred.next[level]
			curr = currPtr.Load()
		}
		if foundLevel == -1 && curr != nil && curr.key == key {
			foundLevel = level
			found = curr
		}
		preds[level] = pred
		succs[level] = curr
	}
	return found, foundLevel
}

// lockPredecessors is a helper function that locks predecessors in the skip list.
// If the operation is an upsert, it locks from top to bottom.
// If the operation is a removal, it locks from bottom to top.
func lockPredecessors[K cmp.Ordered, V any](
	preds []*node[K, V],
	topLevel int,
	isUpsert bool,
) ([]*node[K, V], bool) {
	var lockedPreds []*node[K, V]
	valid := true
	var prevPred *node[K, V]

	// Determine the locking order based on operation type.
	start, end, step := 0, topLevel+1, 1
	if !isUpsert {
		start, end, step = topLevel, -1, -1
	}

	for level := start; valid && level != end; level += step {
		pred := preds[level]
		if pred != prevPred {
			pred.mtx.Lock()
			lockedPreds = append(lockedPreds, pred)
			prevPred = pred
		}
		// Validate that the predecessor is still in a valid state for insertion/removal.
		if pred.marked.Load() {
			valid = false
			break
		}
	}

	// If not valid, unlock all locked predecessors.
	if !valid {
		unlockPredecessors(lockedPreds)
	}

	return lockedPreds, valid
}

// unlockPredecessors unlocks a list of locked predecessors.
func unlockPredecessors[K cmp.Ordered, V any](lockedPreds []*node[K, V]) {
	for _, pred := range lockedPreds {
		pred.mtx.Unlock()
	}
}

// Upsert inserts or updates a node in the skip list.
func (s *SkipList[K, V]) Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error) {
	var (
		preds = make([]*node[K, V], s.maxLevel)
		succs = make([]*node[K, V], s.maxLevel)
	)
	for {
		found, _ := s.findNode(key, preds, succs)
		if found != nil && found.fullyLinked.Load() && !found.marked.Load() {
			// Node found, lock it.
			found.mtx.Lock()
			// Call the check function.
			currValue, _ := found.value.Load().(V)
			newValue, err := check(key, currValue, true)
			if err != nil {
				found.mtx.Unlock()
				return false, err
			}
			found.value.Store(newValue)
			found.mtx.Unlock()
			return true, nil
		} else {
			// Node not found, prepare to insert.
			topLevel := s.randomLevel()
			newNode := &node[K, V]{
				key:   key,
				next:  make([]*atomic.Pointer[node[K, V]], topLevel+1),
				level: topLevel,
			}
			// Initialize the next pointers in newNode.
			for i := range newNode.next {
				var ptr atomic.Pointer[node[K, V]]
				newNode.next[i] = &ptr
			}
			// Call the check function.
			var zeroV V
			newValue, err := check(key, zeroV, false)
			if err != nil {
				return false, err
			}
			newNode.value.Store(newValue)

			// Lock predecessors from highest level down to level 0
			lockedPreds, valid := lockPredecessors(preds, topLevel, true)
			if !valid {
				continue
			}

			// Insert new node.
			for level := 0; level <= topLevel; level++ {
				newNode.next[level].Store(succs[level])
				preds[level].next[level].Store(newNode)
			}
			newNode.fullyLinked.Store(true)

			// Unlock all locked predecessors.
			unlockPredecessors(lockedPreds)
			return true, nil
		}
	}
}

// Remove deletes a node from the skip list.
func (s *SkipList[K, V]) Remove(key K) (removedValue V, removed bool) {
	var (
		preds = make([]*node[K, V], s.maxLevel)
		succs = make([]*node[K, V], s.maxLevel)
	)
	isMarked := false
	var victim *node[K, V]
	topLevel := -1
	for {
		found, _ := s.findNode(key, preds, succs)
		if found != nil && found.fullyLinked.Load() && !found.marked.Load() {
			// Node found, lock it.
			if !isMarked {
				victim = found
				topLevel = victim.level
				victim.mtx.Lock()
				if victim.marked.Load() {
					victim.mtx.Unlock()
					return removedValue, false
				}
				victim.marked.Store(true)
				isMarked = true
				// Do not unlock victim yet
			}
			// Lock predecessors from highest level down to level 0
			lockedPreds, valid := lockPredecessors(preds, topLevel, false)
			if !valid {
				victim.mtx.Unlock()
				continue
			}
			// Remove node.
			for level := topLevel; level >= 0; level-- {
				preds[level].next[level].Store(victim.next[level].Load())
			}
			// Now we can unlock victim
			victim.mtx.Unlock()
			// Unlock all locked predecessors.
			unlockPredecessors(lockedPreds)
			val, _ := victim.value.Load().(V)
			return val, true
		} else {
			return removedValue, false
		}
	}
}

func (s *SkipList[K, V]) Find(key K) (foundValue V, found bool) {
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	foundNode, _ := s.findNode(key, preds, succs)
	if foundNode != nil && foundNode.fullyLinked.Load() && !foundNode.marked.Load() {
		val, _ := foundNode.value.Load().(V)
		return val, true
	}
	return foundValue, false
}

// Query returns all elements with keys between start and end inclusive.
func (s *SkipList[K, V]) Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error) {
	curr := s.head
	// Find the starting point.
	for level := s.maxLevel - 1; level >= 0; level-- {
		nextNode := curr.next[level].Load()
		for nextNode != nil && nextNode.key < start {
			curr = nextNode
			nextNode = curr.next[level].Load()
		}
	}
	// Traverse level 0.
	curr = curr.next[0].Load()
	for curr != nil && curr.key <= end {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
			if curr.fullyLinked.Load() && !curr.marked.Load() {
				val, _ := curr.value.Load().(V)
				results = append(results, Pair[K, V]{Key: curr.key, Value: val})
			}
			curr = curr.next[0].Load()
		}
	}
	return results, nil
}
