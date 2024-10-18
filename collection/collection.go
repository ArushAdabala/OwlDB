// Package collection implements the doccontainerinterface functions on the collection
// structure which is capable of containing and modifying internal documents.
package collection

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// A Collection is a structure which contains a skiplist of documents.
type Collection struct {
	docs     *skiplist.SkipList[string, interfaces.Document]
	fullPath string
}

// AddDocument adds a new document to the collection. If the document was not
// properly added to the collection, it returns false.
func (coll *Collection) AddDocument(name string, doc interfaces.Document) bool {
	updated, err := coll.docs.Upsert(name, func(key string, currValue interfaces.Document, exists bool) (interfaces.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

// GetDocObject returns the document object associated with name in
// the collection. This is in contrast to GetDocument.
func (coll *Collection) GetDocObject(name string) interfaces.Document {
	doc, found := coll.docs.Find(name)
	if !found {
		return nil
	}

	return doc
}

// GetDocument gets a document's contents from the collection, and returns the mapping which
// should be marshalled and returned on a GET request. This is in contrast with GetDocObject.
func (coll *Collection) GetDocument(w http.ResponseWriter, name string) []byte {
	doc := coll.GetDocObject(name)
	if doc == nil {
		return nil
	}
	marshalled, err := doc.MarshalJSON()
	if err != nil {
		return nil
	}
	return marshalled
}

func (coll *Collection) GetAllDocObjs(w http.ResponseWriter) []interfaces.Document {
	results, err := coll.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]interfaces.Document, 0)
	for _, pair := range results {
		document := pair.Value
		doclist = append(doclist, document)
	}
	return doclist
}

// GetAllDocuments gets all documents contained in the collection's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a collection.
func (coll *Collection) GetAllDocuments(w http.ResponseWriter) [][]byte {
	results, err := coll.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([][]byte, 0)
	for _, pair := range results {
		document := pair.Value
		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(document.GetContent(), &jsonVal)
		if err != nil {
			slog.Error("Errored in the middle of unmarshalling a document's contents", "docname", pair.Key, "error", err.Error())
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return nil
		}

		marshalled, err := document.MarshalJSON()
		if err != nil {
			return nil
		}
		doclist = append(doclist, marshalled)
	}
	return doclist
}

func (coll *Collection) GetFullPath() string {
	return coll.fullPath
}

// A collFactory is a struct for creating new collections.
type collFactory struct {
}

// NewFactory creates a new collection factory.
func NewFactory() *collFactory {
	return &collFactory{}
}

// CreateCollection creates a new collection with its document storage initialized.
func (f collFactory) CreateCollection(fullPath string) interfaces.DocumentContainer {
	newcoll := Collection{
		docs:     skiplist.NewSkipList[string, interfaces.Document](16, 0.5),
		fullPath: fullPath,
	}

	return &newcoll
}
