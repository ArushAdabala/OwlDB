package skiplist

import (
	"cmp"
	"context"
)

type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// this will be the skip list format that both database and collections should implement eventually
type DBIndex[K cmp.Ordered, V any] interface {
	Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error)
	Remove(key K) (removedValue V, removed bool)
	Find(key K) (foundValue V, found bool)
	Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error)
}

func Upsert[K cmp.Ordered, V any](key K, check UpdateCheck[K, V]) (updated bool, err error) {
	return false, nil
}

func Remove[K cmp.Ordered, V any](key K) (removedValue V, removed bool) {
	panic("not implemented")
}

func Find[K cmp.Ordered, V any](key K) (foundValue V, found bool) {
	panic("not implemeneted")
}

func Query[K cmp.Ordered, V any](ctx context.Context, start K, end K) (results []Pair[K, V], err error) {
	panic("not implemented")
}
