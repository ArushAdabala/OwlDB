package collection

import (
	"net/http"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
)

// Mock document type for testing
type mockDocument struct {
	content    []byte
	returnPath string
	fullPath   string
}

func (m *mockDocument) GetContent() []byte {
	return m.content
}

func (m *mockDocument) GetReturnPath() string {
	return m.returnPath
}

func (m *mockDocument) SetReturnPath(path string) {
	m.returnPath = path
}

func (m *mockDocument) GetCollection(name string) interfaces.DocumentContainer {
	return nil
}

func (m *mockDocument) AddCollection(name string, coll interfaces.DocumentContainer) {}

func (m *mockDocument) GetFullPath() string {
	return m.fullPath
}

func (m *mockDocument) SetFullPath(path string) {
	m.fullPath = path
}

func (m *mockDocument) Marshaller() interfaces.DocContent {
	return &mockDocContent{contentPath: m.returnPath, content: m.content}
}

// Mock implementation of DocContent for testing
type mockDocContent struct {
	contentPath string
	content     []byte
}

func (m *mockDocContent) GetContentPath() string {
	return m.contentPath
}

// Mock ResponseWriter for testing
type mockResponseWriter struct{}

func (m *mockResponseWriter) Header() http.Header {
	return http.Header{}
}

func (m *mockResponseWriter) Write([]byte) (int, error) {
	return 0, nil
}

func (m *mockResponseWriter) WriteHeader(statusCode int) {}

func TestAddDocument(t *testing.T) {
	factory := NewFactory()
	coll := factory.CreateCollection("/mock/collection")

	doc := &mockDocument{
		content: []byte(`{"key": "value"}`),
	}

	if !coll.AddDocument("testDoc", doc) {
		t.Error("Expected document to be added, but it was not")
	}

	if retrievedDoc := coll.GetDocObject("testDoc"); retrievedDoc == nil {
		t.Error("Expected to retrieve added document, but got nil")
	}
}

func TestDeleteDocument(t *testing.T) {
	factory := NewFactory()
	coll := factory.CreateCollection("/mock/collection")

	doc := &mockDocument{
		content: []byte(`{"key": "value"}`),
	}

	coll.AddDocument("testDoc", doc)
	coll.DeleteDocument("testDoc")

	if retrievedDoc := coll.GetDocObject("testDoc"); retrievedDoc != nil {
		t.Error("Expected document to be deleted, but it still exists")
	}
}

func TestGetDocObj(t *testing.T) {
	factory := NewFactory()
	coll := factory.CreateCollection("/mock/collection")

	doc := &mockDocument{
		content: []byte(`{"key": "value"}`),
	}

	coll.AddDocument("testDoc", doc)

	// Attempt to retrieve the document object
	retrievedDoc := coll.GetDocObject("testDoc")

	if retrievedDoc == nil {
		t.Error("Expected to retrieve document object, but got nil")
	}

	// Check if the retrieved document's content matches the original document's content
	if string(retrievedDoc.GetContent()) != string(doc.GetContent()) {
		t.Errorf("Retrieved document content mismatch: got %s, want %s", retrievedDoc.GetContent(), doc.GetContent())
	}

	// Try to retrieve a non-existent document
	missingDoc := coll.GetDocObject("nonExistentDoc")
	if missingDoc != nil {
		t.Error("Expected nil for non-existent document, but got a document object")
	}
}

func TestGetDocument(t *testing.T) {
	factory := NewFactory()
	coll := factory.CreateCollection("/mock/collection")

	doc := &mockDocument{
		content:    []byte(`{"key": "value"}`),
		returnPath: "/mock/return/path",
		fullPath:   "/mock/full/path",
	}

	coll.AddDocument("testDoc", doc)

	w := &mockResponseWriter{}
	retrievedDoc := coll.GetDocument(w, "testDoc")

	if retrievedDoc == nil {
		t.Error("Expected to retrieve document, but got nil")
	}

	if string(retrievedDoc.GetContentPath()) != doc.GetReturnPath() {
		t.Errorf("Retrieved document content path mismatch: got %s, want %s", retrievedDoc.GetContentPath(), doc.GetReturnPath())
	}
}

func TestGetAllDocuments(t *testing.T) {
	factory := NewFactory()
	db := factory.CreateCollection("/mock/db")

	doc1 := &mockDocument{
		content:    []byte(`{"key": "value1"}`),
		returnPath: "/mock/return/path1",
		fullPath:   "/mock/full/path1",
	}
	doc2 := &mockDocument{
		content:    []byte(`{"key": "value2"}`),
		returnPath: "/mock/return/path2",
		fullPath:   "/mock/full/path2",
	}

	db.AddDocument("testDoc1", doc1)
	db.AddDocument("testDoc2", doc2)

	w := &mockResponseWriter{}
	retrievedDocs := db.GetAllDocuments(w)

	if len(retrievedDocs) != 2 {
		t.Errorf("Expected 2 documents, got %d", len(retrievedDocs))
	}
}

func TestGetAllDocObjs(t *testing.T) {
	factory := NewFactory()
	db := factory.CreateCollection("/mock/db")

	doc1 := &mockDocument{
		content:    []byte(`{"key": "value1"}`),
		returnPath: "/mock/return/path1",
		fullPath:   "/mock/full/path1",
	}
	doc2 := &mockDocument{
		content:    []byte(`{"key": "value2"}`),
		returnPath: "/mock/return/path2",
		fullPath:   "/mock/full/path2",
	}

	db.AddDocument("testDoc1", doc1)
	db.AddDocument("testDoc2", doc2)

	w := &mockResponseWriter{}
	retrievedDocs := db.GetAllDocObjs(w)

	if len(retrievedDocs) != 2 {
		t.Errorf("Expected 2 document objects, got %d", len(retrievedDocs))
	}
}