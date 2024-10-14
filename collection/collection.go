// Package collection implements the doccontainerinterface functions on the collection
// structure which is capable of containing and modifying internal documents.
package collection

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

// A Collection is a structure which contains a map of documents.
type Collection struct {
	mu   sync.Mutex
	docs map[string]interfaces.Document
}

// AddDocument adds a new document to the collection. If the document was not
// properly added to the collection, it returns false.
func (coll *Collection) AddDocument(name string, doc interfaces.Document) bool {
	coll.mu.Lock()
	defer coll.mu.Unlock()

	coll.docs[name] = doc
	return coll.docs[name] != nil
}

// GetDocObject returns the document object associated with name in
// the collection. This is in contrast to GetDocument.
func (coll *Collection) GetDocObject(name string) interfaces.Document {
	coll.mu.Lock()
	defer coll.mu.Unlock()

	doc, ok := coll.docs[name]
	if !ok {
		return nil
	}

	return doc
}

// GetDocument gets a document's contents from the collection, and returns the mapping which
// should be marshalled and returned on a GET request. This is in contrast with GetDocObject.
func (coll *Collection) GetDocument(w http.ResponseWriter, name string) map[string]any {
	coll.mu.Lock()
	defer coll.mu.Unlock()

	doc, ok := coll.docs[name]
	if !ok {
		return nil
	}

	var jsonVal jsondata.JSONValue
	err := json.Unmarshal(doc.GetContent(), &jsonVal)
	if err != nil {
		slog.Error("Errored in the middle of unmarshalling for getting all documents", "error", err.Error())
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	return map[string]any{
		"path": doc.GetReturnPath(),
		"doc":  jsonVal,
		"meta": map[string]any{
			"createdBy":      doc.GetCreatedBy(),
			"createdAt":      doc.GetCreatedAt(),
			"lastModifiedBy": doc.GetLastModifiedBy(),
			"lastModifiedAt": doc.GetLastModifiedAt(),
		},
	}
}

// GetAllDocuments gets all documents contained in the collection's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a collection.
func (coll *Collection) GetAllDocuments(w http.ResponseWriter) []map[string]any {
	coll.mu.Lock()
	defer coll.mu.Unlock()

	doclist := make([]map[string]any, 0)
	for docName, document := range coll.docs {
		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(document.GetContent(), &jsonVal)
		if err != nil {
			slog.Error("Errored in the middle of unmarshalling a document's contents", "docname", docName, "error", err.Error())
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return nil
		}

		doclist = append(doclist, map[string]any{
			"path": document.GetReturnPath(),
			"doc":  jsonVal,
			"meta": map[string]any{
				"CreatedBy":      document.GetCreatedBy(),
				"CreatedAt":      document.GetCreatedAt(),
				"LastModifiedBy": document.GetLastModifiedBy(),
				"LastModifiedAt": document.GetLastModifiedAt(),
			},
		})
	}
	return doclist
}

// A collFactory is a struct for creating new collections.
type collFactory struct {
}

// NewFactory creates a new collection factory.
func NewFactory() *collFactory {
	return &collFactory{}
}

// CreateCollection creates a new collection with its document storage initialized.
func (f collFactory) CreateCollection() interfaces.DocumentContainer {
	newcoll := Collection{
		docs: make(map[string]interfaces.Document),
	}

	return &newcoll
}
