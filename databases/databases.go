package databases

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

type database struct {
	documents []document
}

type document struct {
	content     []byte
	metadata    metadata
	Collections []collection
}

type metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

type collection struct {
	documents []document
}

func New() database {
	my_database := database{
		documents: make([]document, 0),
	}

	return my_database
}

func (db *database) AddDocument(doc document) {
	db.documents = append(db.documents, doc)
}

// func (db *database) Upsert[K cmp.Ordered, V any](key K, check UpdateCheck[K, V]) (updated bool, err error)
