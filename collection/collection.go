// Package collection implements the doccontainerinterface functions on the collection
// structure which is capable of containing and modifying internal documents.
package collection

import (
	"context"
	"errors"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// A Collection is a structure which contains a skiplist of documents.
type Collection struct {
	docs *skiplist.SkipList[string, interfaces.Document]
}

// AddDocument adds a new document to the collection. If the document was not
// properly added to the collection, it returns false.
func (coll *Collection) AddDocument(name string, doc interfaces.Document) bool {
	updated, err := coll.docs.Upsert(name, func(key string, currValue interfaces.Document, exists bool) (interfaces.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

// AddDocument adds a new document to the database. If the document was not
// properly added to the database, it returns false.
func (coll *Collection) UpdateDocument(name string, content []byte, schemaPath string) (bool, error) {
	updated, err := coll.docs.Upsert(name, func(key string, currValue interfaces.Document, exists bool) (interfaces.Document, error) {
		if !exists {
			return nil, errors.New("document not found")
		}
		err := currValue.ApplyPatches(content, schemaPath)
		if err != nil {
			return currValue, err
		}
		return currValue, nil
	})
	return updated, err
}

// AddDocument adds a new document to the database. If the document was not
// properly added to the database, it returns false.
func (coll *Collection) DeleteDocument(name string) {
	coll.docs.Remove(name)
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
func (coll *Collection) GetDocument(w http.ResponseWriter, name string) interfaces.DocContent {
	doc := coll.GetDocObject(name)
	if doc == nil {
		return nil
	}
	return doc.Marshaller()
}

// GetAllDocuments gets all documents contained in the collection's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a collection.
func (coll *Collection) GetAllDocuments(w http.ResponseWriter) []interfaces.DocContent {
	results, err := coll.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]interfaces.DocContent, 0)
	for _, pair := range results {
		doc := pair.Value
		if doc == nil {
			return nil
		}

		doclist = append(doclist, doc.Marshaller())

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
		docs: skiplist.NewSkipList[string, interfaces.Document](16, 0.5),
	}

	return &newcoll
}
