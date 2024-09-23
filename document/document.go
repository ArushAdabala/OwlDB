package document

import (
	"sync"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

type Document struct {
	mu             sync.Mutex
	content        []byte
	createdBy      string // can this be private?
	createdAt      int    // can this be private?
	lastModifiedBy string
	lastModifiedAt int
}

func (doc Document) GetContent() []byte {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.content
}

func (doc Document) GetCreatedBy() string {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.createdBy
}

func (doc Document) GetCreatedAt() int {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.createdAt
}

func (doc Document) GetLastModifiedBy() string {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.lastModifiedBy
}

func (doc Document) GetLastModifiedAt() int {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.lastModifiedAt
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
		createdBy:      "default",
		createdAt:      int(time.Now().Unix()),
		lastModifiedBy: "default",
		lastModifiedAt: int(time.Now().Unix()),
	}
	return newDoc
}
