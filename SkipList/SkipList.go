package SkipList

import (
	"cmp"
	"context"
	"math/rand"
	"sync"
	"sync/atomic"
)

type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

type node[K cmp.Ordered, V any] struct {
	mtx sync.Mutex

	key   K
	value atomic.Value

	next  []*atomic.Pointer[node[K, V]]
	level int

	marked      atomic.Bool
	fullyLinked atomic.Bool
}

type SkipList[K cmp.Ordered, V any] struct {
	head        *node[K, V]
	maxLevel    int
	probability float64
}

func NewSkipList[K cmp.Ordered, V any](maxLevel int, probability float64) *SkipList[K, V] {
	if maxLevel <= 0 {
		maxLevel = 16
	}
	if probability <= 0 || probability >= 1 {
		probability = 0.5
	}
	head := &node[K, V]{
		next:  make([]*atomic.Pointer[node[K, V]], maxLevel),
		level: maxLevel - 1,
	}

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

func (s *SkipList[K, V]) randomLevel() int {
	level := 0
	for rand.Float64() < s.probability && level < s.maxLevel-1 {
		level++
	}
	return level
}

func (s *SkipList[K, V]) find(key K, preds, succs []*node[K, V]) (found *node[K, V], foundLevel int) {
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

func (s *SkipList[K, V]) Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error) {
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	for {
		found, _ := s.find(key, preds, succs)
		if found != nil && !found.marked.Load() {
			for !found.fullyLinked.Load() {
				continue
			}

			found.mtx.Lock()
			defer found.mtx.Unlock()

			newValue, err := check(key, found.value.Load().(V), true)
			if err != nil {
				return false, err
			}

			found.value.Store(newValue)
			return true, nil
		}

		topLevel := s.randomLevel()
		newNode := s.createNode(key, topLevel, check)
		if newNode == nil {
			return false, err
		}

		locked, valid := s.lockPredecessors(preds, succs, topLevel, true)
		if !valid {
			s.unlockPredecessors(locked)
			continue
		}

		for level := 0; level <= topLevel; level++ {
			newNode.next[level].Store(succs[level])
			preds[level].next[level].Store(newNode)
		}
		newNode.fullyLinked.Store(true)

		s.unlockPredecessors(locked)
		return true, nil
	}
}

func (s *SkipList[K, V]) Remove(key K) (removedValue V, removed bool) {
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	isMarked := false
	var victim *node[K, V]
	topLevel := -1
	for {
		foundNode, _ := s.find(key, preds, succs)
		if foundNode == nil || !foundNode.fullyLinked.Load() || foundNode.marked.Load() {
			return removedValue, false
		}

		victim = foundNode
		if !isMarked {
			topLevel = victim.level
			victim.mtx.Lock()
			defer victim.mtx.Unlock()

			if victim.marked.Load() {
				return removedValue, false
			}

			victim.marked.Store(true)
			isMarked = true
		}

		lockedPreds, valid := s.lockPredecessors(preds, succs, topLevel, false)
		if !valid {
			s.unlockPredecessors(lockedPreds)
			continue
		}

		for level := topLevel; level >= 0; level-- {
			preds[level].next[level].Store(victim.next[level].Load())
		}

		s.unlockPredecessors(lockedPreds)
		val, _ := victim.value.Load().(V)
		return val, true
	}
}

func (s *SkipList[K, V]) Find(key K) (foundValue V, found bool) {
	var preds = make([]*node[K, V], s.maxLevel)
	var succs = make([]*node[K, V], s.maxLevel)

	foundNode, _ := s.find(key, preds, succs)
	if foundNode != nil && foundNode.fullyLinked.Load() && !foundNode.marked.Load() {
		val, _ := foundNode.value.Load().(V)
		return val, true
	}
	return foundValue, false
}

func (s *SkipList[K, V]) Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error) {
	curr := s.findStartNode(s.head, start)

	for curr != nil && curr.key <= end {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		if curr.fullyLinked.Load() && !curr.marked.Load() {
			val, _ := curr.value.Load().(V)
			results = append(results, Pair[K, V]{Key: curr.key, Value: val})
		}
		curr = curr.next[0].Load()
	}
	return results, nil
}

func (s *SkipList[K, V]) findStartNode(curr *node[K, V], start K) *node[K, V] {
	for level := s.maxLevel - 1; level >= 0; level-- {
		nextNode := curr.next[level].Load()
		for nextNode != nil && nextNode.key < start {
			curr = nextNode
			nextNode = curr.next[level].Load()
		}
	}
	return curr.next[0].Load()
}

func (s *SkipList[K, V]) createNode(key K, topLevel int, check UpdateCheck[K, V]) *node[K, V] {
	newNode := &node[K, V]{
		key:   key,
		next:  make([]*atomic.Pointer[node[K, V]], topLevel+1),
		level: topLevel,
	}
	for i := range newNode.next {
		var ptr atomic.Pointer[node[K, V]]
		newNode.next[i] = &ptr
	}

	var currVal V
	newValue, err := check(key, currVal, false)
	if err != nil {
		return nil
	}
	newNode.value.Store(newValue)
	return newNode
}

func (s *SkipList[K, V]) lockPredecessors(preds, succs []*node[K, V], topLevel int, upsert bool) ([]*node[K, V], bool) {
	var locked []*node[K, V]
	var prev *node[K, V]
	valid := true

	if upsert {
		for level := topLevel; valid && level >= 0; level-- {
			if preds[level] != prev {
				preds[level].mtx.Lock()
				locked = append(locked, preds[level])
				prev = preds[level]
			}
			marked := preds[level].marked.Load() || (succs[level] != nil && succs[level].marked.Load())
			connected := preds[level].next[level].Load() != succs[level]
			valid = !(marked || connected)
		}
	} else {
		for level := 0; valid && level <= topLevel; level++ {
			if preds[level] != prev {
				preds[level].mtx.Lock()
				locked = append(locked, preds[level])
				prev = preds[level]
			}
			marked := preds[level].marked.Load() || (succs[level] != nil && succs[level].marked.Load())
			connected := preds[level].next[level].Load() != succs[level]
			valid = !(marked || connected)
		}
	}
	return locked, valid
}

func (s *SkipList[K, V]) unlockPredecessors(locked []*node[K, V]) {
	for _, pred := range locked {
		pred.mtx.Unlock()
	}
}
