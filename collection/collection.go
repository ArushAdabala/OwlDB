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

// A skiplist of documents.
type Collection struct {
	docs *skiplist.SkipList[string, interfaces.Document]
}

// Adds a new document to a database.
func (coll *Collection) AddDocument(name string, doc interfaces.Document) bool {
	updated, err := coll.docs.Upsert(name, func(key string, currValue interfaces.Document, exists bool) (interfaces.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

func (coll *Collection) GetDocObject(name string) interfaces.Document {
	doc, found := coll.docs.Find(name)
	if !found {
		return nil
	}

	return doc
}

// Gets a document from a database.
func (coll *Collection) GetDocument(w http.ResponseWriter, name string) map[string]any {
	doc, found := coll.docs.Find(name)
	if !found {
		return nil
	}

	var jsonVal jsondata.JSONValue
	err := json.Unmarshal(doc.GetContent(), &jsonVal)
	if err != nil {
		slog.Error("Errored in the middle of unmarshalling for getting a document", "error", err.Error())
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

// Gets all documents from a database.
func (coll *Collection) GetAllDocuments(w http.ResponseWriter) []map[string]any {
	results, err := coll.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]map[string]any, 0)
	for _, pair := range results {
		document := pair.Value
		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(document.GetContent(), &jsonVal)
		if err != nil {
			slog.Error("Errored in the middle of unmarshalling a document's contents", "docname", pair.Key, "error", err.Error())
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

type collFactory struct {
}

func NewFactory() *collFactory {
	return &collFactory{}
}

func (f collFactory) CreateCollection() interfaces.DocumentContainer {
	newcoll := Collection{
		docs: skiplist.NewSkipList[string, interfaces.Document](16, 0.5),
	}

	return &newcoll
}
