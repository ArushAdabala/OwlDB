package document

import (
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// A document containing content and metadata.
type Document struct {
	content    []byte
	metadata   metadata
	colls      *skiplist.SkipList[string, interfaces.DocumentContainer]
	returnPath string // This is the path that is returned when making a GET request where documents are returned.
}

type metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

// Gets a document's content.
func (doc *Document) GetContent() []byte {
	return doc.content
}

// Gets the user who created the document.
func (doc *Document) GetCreatedBy() string {
	return doc.metadata.createdBy
}

// Gets the timestamp of when the document was created.
func (doc *Document) GetCreatedAt() int {
	return doc.metadata.createdAt
}

// Gets the user who last modified the document.
func (doc *Document) GetLastModifiedBy() string {
	return doc.metadata.lastModifiedBy
}

// Gets the timestamp of when the document was last modified.
func (doc *Document) GetLastModifiedAt() int {
	return doc.metadata.lastModifiedAt
}

func (doc *Document) GetReturnPath() string {
	return doc.returnPath
}

func (doc *Document) GetCollection(name string) interfaces.DocumentContainer {
	coll, found := doc.colls.Find(name)
	if !found {
		return nil
	}

	return coll
}

func (doc *Document) AddCollection(name string, coll interfaces.DocumentContainer) {
	doc.colls.Upsert(name, func(key string, currValue interfaces.DocumentContainer, exists bool) (interfaces.DocumentContainer, error) {
		return coll, nil
	})
}

// Factory for making document instances.
type docFactory struct {
}

// Creates and returns new instance of docFactory.
func NewFactory() *docFactory {
	odbf := &docFactory{}
	return odbf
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
		colls:      skiplist.NewSkipList[string, interfaces.DocumentContainer](16, 0.5),
		returnPath: returnPath,
	}
	return &newDoc
}
