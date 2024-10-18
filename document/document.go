// Package document implements the document interface functions on the document
// structure.
package document

import (
	"encoding/json"
	"log/slog"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// type writeFlusher interface {
// 	http.ResponseWriter
// 	http.Flusher
// }

// A Document consists of its JSON content, the unalterable metadata, and its
// associated collections.
type Document struct {
	content    []byte
	metadata   Metadata
	colls      *skiplist.SkipList[string, interfaces.DocumentContainer]
	returnPath string // This is the path that is returned when making a GET request where documents are returned.
	//docSubscribers map[string]sseinterface.Subscriber // map of token to document subscribers
	fullPath string
}

// metadata is the data which is set upon a document's creation, and always
// remains part of that document.
type Metadata struct {
	CreatedBy      string `json:"createdBy"`
	CreatedAt      int    `json:"createdAt"`
	LastModifiedBy string `json:"lastModifiedBy"`
	LastModifiedAt int    `json:"lastModifiedAt"`
}

type DocContents struct {
	Path string             `json:"path"`
	Doc  jsondata.JSONValue `json:"doc"`
	Meta Metadata           `json:"meta"`
}

// GetContent gets a document's content.
func (doc *Document) GetContent() []byte {
	return doc.content
}

// GetCreatedBy gets the user who created the document.
func (md *Metadata) GetCreatedBy() string {
	return md.CreatedBy
}

// GetCreatedAt gets the timestamp of when the document was created.
func (md *Metadata) GetCreatedAt() int {
	return md.CreatedAt
}

// GetLastModifiedBy gets the user who last modified the document.
func (md *Metadata) GetLastModifiedBy() string {
	return md.LastModifiedBy
}

// GetLastModifiedAt gets the timestamp of when the document was last modified.
func (md *Metadata) GetLastModifiedAt() int {
	return md.LastModifiedAt
}

// GetReturnPath gets the path which is part of the response on a GET request.
func (doc *Document) GetReturnPath() string {
	return doc.returnPath
}

// GetCollection gets the collection in the document's map of collections associated
// with name.
func (doc *Document) GetCollection(name string) interfaces.DocumentContainer {
	coll, found := doc.colls.Find(name)
	slog.Info("collections was", "found", found, "with coll", name)

	if !found {
		return nil
	}

	return coll
}

// AddCollection adds coll to the document's map of collections associated with name.
func (doc *Document) AddCollection(name string, coll interfaces.DocumentContainer) {
	doc.colls.Upsert(name, func(key string, currValue interfaces.DocumentContainer, exists bool) (interfaces.DocumentContainer, error) {
		return coll, nil
	})
	_, found := doc.colls.Find(name)
	slog.Info("collections was", "found", found, "with coll", name)
}

func (doc *Document) Marshaller() interfaces.DocContent {
	var jsonVal jsondata.JSONValue
	if err := json.Unmarshal(doc.GetContent(), &jsonVal); err != nil {
		slog.Error("Errored while unmarshalling a single document", "doc contents", doc.GetContent(), "error", err.Error())
		//http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	var docContents = DocContents{
		Path: doc.GetReturnPath(),
		Doc:  jsonVal,
		Meta: doc.metadata,
	}
	slog.Info("Meta search in Marshaller", "meta", doc.metadata)
	return docContents
}

func (doc *Document) GetFullPath() string {
	return doc.fullPath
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
func (f docFactory) CreateDocument(content []byte, returnPath, fullPath string) interfaces.Document {
	newDoc := Document{
		content: content,
		metadata: Metadata{
			CreatedBy:      "default",
			CreatedAt:      int(time.Now().UnixMilli()),
			LastModifiedBy: "default",
			LastModifiedAt: int(time.Now().UnixMilli()),
		},
		colls:      skiplist.NewSkipList[string, interfaces.DocumentContainer](16, 0.5),
		returnPath: returnPath,
		fullPath:   fullPath,
		//docSubscribers: make(map[string]*DocSubscribers),
	}
	return &newDoc
}
