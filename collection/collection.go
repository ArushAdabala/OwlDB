// Package collection implements the doccontainerinterface functions on the collection
// structure which is capable of containing and modifying internal documents.
package collection

import (
	"context"
	"errors"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// A Collection is a structure which contains a skiplist of documents.
type Collection struct {
	docs     skiplistInterface.DBIndex[string, containers.Document]
	fullPath string
}

// AddDocument adds a new document to the collection. If the document was not
// properly added to the collection, it returns false.
func (coll *Collection) AddDocument(name string, doc containers.Document) bool {
	updated, err := coll.docs.Upsert(name, func(key string, currValue containers.Document, exists bool) (containers.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

func (coll *Collection) UpdateDocument(name string, content []byte, schemaPath string, username string) (bool, error) {
	updated, err := coll.docs.Upsert(name, func(key string, currValue containers.Document, exists bool) (containers.Document, error) {
		if !exists {
			return nil, errors.New("document not found")
		}
		err := currValue.ApplyPatches(content, schemaPath, username)
		if err != nil {
			return currValue, err
		}
		return currValue, nil
	})
	return updated, err
}

// DeleteDocument deletes the document associated with name from the database.
func (coll *Collection) DeleteDocument(name string) {
	coll.docs.Remove(name)
}

// GetDocObject returns the document object associated with name in
// the collection. This is in contrast to GetDocument.
func (coll *Collection) GetDocObject(name string) containers.Document {
	doc, found := coll.docs.Find(name)
	if !found {
		return nil
	}

	return doc
}

// GetDocument gets a document's contents from the collection, and returns the mapping which
// should be marshalled and returned on a GET request. This is in contrast with GetDocObject.
func (coll *Collection) GetDocument(w http.ResponseWriter, name string) containers.DocContent {
	doc := coll.GetDocObject(name)
	if doc == nil {
		return nil
	}
	return doc.Marshaller()
}

// GetAllDocObjs returns all document objects in
// the collection. This is in contrast to GetAllDocuments.
func (coll *Collection) GetAllDocObjs(w http.ResponseWriter) []containers.Document {
	results, err := coll.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]containers.Document, 0)
	for _, pair := range results {
		document := pair.GetValue()
		doclist = append(doclist, document)
	}
	return doclist
}

// GetAllDocuments gets all documents contained in the collection's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a collection.
func (coll *Collection) GetAllDocuments(w http.ResponseWriter) []containers.DocContent {
	results, err := coll.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]containers.DocContent, 0)
	for _, pair := range results {
		doc := pair.GetValue()
		if doc == nil {
			return nil
		}

		doclist = append(doclist, doc.Marshaller())

	}
	return doclist
}

// GetFullPath returns the full path for the collection, which is used for keeping track
// of subscribers to collections.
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
func (f collFactory) CreateCollection(fullPath string, docslfactory skiplistInterface.SkipListFactory[string, containers.Document]) containers.DocumentContainer {
	newcoll := Collection{
		docs:     docslfactory.CreateSkipList(16, 0.5),
		fullPath: fullPath,
	}

	return &newcoll
}
