package document

import (
	"sync"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

type Document struct {
	mu             sync.Mutex
	content        []byte
	CreatedBy      string // can this be private?
	CreatedAt      int    // can this be private?
	LastModifiedBy string
	LastModifiedAt int
}

func (doc Document) GetContent() []byte {
	return doc.content
}

func (doc Document) GetCreatedBy() string {
	return doc.CreatedBy
}

func (doc Document) GetCreatedAt() int {
	return doc.CreatedAt
}

func (doc Document) GetLastModifiedBy() string {
	return doc.LastModifiedBy
}

func (doc Document) GetLastModifiedAt() int {
	return doc.LastModifiedAt
}

type docFactory struct {
}

func NewFactory() *docFactory {
	odbf := &docFactory{}
	return odbf
}

func (f docFactory) CreateDocument(content []byte) documentinterface.Document {
	newDoc := Document{
		content:        content,
		CreatedBy:      "default",
		CreatedAt:      int(time.Now().Unix()),
		LastModifiedBy: "default",
		LastModifiedAt: int(time.Now().Unix()),
	}
	return newDoc
}
