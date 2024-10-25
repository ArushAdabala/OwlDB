package skiplistInterface

import (
	"cmp"
	"context"
)

type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

type Pair[K cmp.Ordered, V any] interface {
	GetKey() K
	GetValue() V
}

type PairFactory[K cmp.Ordered, V any] interface {
	CreatePair(key K, value V) Pair[K, V]
}

type DBIndex[K cmp.Ordered, V any] interface {
	Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error)
	Remove(key K) (removedValue V, removed bool)
	Find(key K) (foundValue V, found bool)
	Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error)
}

type SkipListFactory[K cmp.Ordered, V any] interface {
	CreateSkipList(maxLevel int, p float64) DBIndex[K, V]
}
