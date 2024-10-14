// Package document implements the document interface functions on the document
// structure.
package document

import (
	"sync"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
)

// A Document consists of its JSON content, the unalterable metadata, and its
// associated collections.
type Document struct {
	mu         sync.Mutex
	content    []byte
	metadata   metadata
	colls      map[string]interfaces.DocumentContainer
	returnPath string // This is the path that is returned when making a GET request where documents are returned.
}

// metadata is the data which is set upon a document's creation, and always
// remains part of that document.
type metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

// GetContent gets a document's content.
func (doc *Document) GetContent() []byte {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.content
}

// GetCreatedBy gets the user who created the document.
func (doc *Document) GetCreatedBy() string {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.metadata.createdBy
}

// GetCreatedAt gets the timestamp of when the document was created.
func (doc *Document) GetCreatedAt() int {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.metadata.createdAt
}

// GetLastModifiedBy gets the user who last modified the document.
func (doc *Document) GetLastModifiedBy() string {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.metadata.lastModifiedBy
}

// GetLastModifiedAt gets the timestamp of when the document was last modified.
func (doc *Document) GetLastModifiedAt() int {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.metadata.lastModifiedAt
}

// GetReturnPath gets the path which is part of the response on a GET request.
func (doc *Document) GetReturnPath() string {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.returnPath
}

// GetCollection gets the collection in the document's map of collections associated
// with name.
func (doc *Document) GetCollection(name string) interfaces.DocumentContainer {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	return doc.colls[name]
}

// AddCollection adds coll to the document's map of collections associated with name.
func (doc *Document) AddCollection(name string, coll interfaces.DocumentContainer) {
	doc.mu.Lock()
	defer doc.mu.Unlock()

	doc.colls[name] = coll
}

// Factory for making document instances.
type docFactory struct {
}

// Creates and returns new instance of docFactory.
func NewFactory() *docFactory {
	docf := &docFactory{}
	return docf
}

// Creates and returns a new document instance.
func (f docFactory) CreateDocument(content []byte, returnPath string) interfaces.Document {
	newDoc := Document{
		content: content,
		metadata: metadata{
			createdBy:      "default",
			createdAt:      int(time.Now().Unix()),
			lastModifiedBy: "default",
			lastModifiedAt: int(time.Now().Unix()),
		},
		colls:      make(map[string]interfaces.DocumentContainer),
		returnPath: returnPath,
	}
	return &newDoc
}
