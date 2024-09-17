package document

import (
	"sync"
)

type Document struct {
	Mu          sync.Mutex
	Content     []byte
	Metadata    Metadata
	Collections map[string]Collection
}

type StrippedDoc struct {
	Mu          sync.Mutex
	Content     []byte
	Collections map[string]Collection
}

type Metadata struct {
	CreatedBy      string
	CreatedAt      int
	LastModifiedBy string
	LastModifiedAt int
}

type Collection struct {
	Mu        sync.Mutex
	documents map[string]Document
}
