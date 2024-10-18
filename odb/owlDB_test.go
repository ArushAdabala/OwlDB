package odb_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odb"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
)

// Mocking a simple DocumentContainer for testing.
type mockDocumentContainer struct {
	name      string
	documents map[string]interfaces.Document // Store documents directly
}

// NewMockDocumentContainer initializes a new mockDocumentContainer.
func NewMockDocumentContainer(name string) *mockDocumentContainer {
	return &mockDocumentContainer{
		name:      name,
		documents: make(map[string]interfaces.Document),
	}
}

// AddDocument implements interfaces.DocumentContainer.
func (m *mockDocumentContainer) AddDocument(name string, doc interfaces.Document) bool {
	m.documents[name] = doc // Store the document directly
	return true
}

// DeleteDocument implements interfaces.DocumentContainer.
func (m *mockDocumentContainer) DeleteDocument(name string) {
	delete(m.documents, name)
}

// GetDocument implements interfaces.DocumentContainer.
func (m *mockDocumentContainer) GetDocument(w http.ResponseWriter, name string) interfaces.DocContent {
	if doc, found := m.documents[name]; found {
		return doc.Marshaller() // Call Marshaller() on the actual document
	}
	return nil
}

// GetDocObject implements interfaces.DocumentContainer.
func (m *mockDocumentContainer) GetDocObject(name string) interfaces.Document {
	return m.documents[name] // Return the document directly
}

// GetAllDocuments implements interfaces.DocumentContainer.
func (m *mockDocumentContainer) GetAllDocuments(w http.ResponseWriter) []interfaces.DocContent {
	var allDocs []interfaces.DocContent
	for _, doc := range m.documents {
		allDocs = append(allDocs, doc.Marshaller()) // Call Marshaller() on the actual document
	}
	return allDocs
}

// GetAllDocObjs returns all documents as a slice of interfaces.Document.
func (m *mockDocumentContainer) GetAllDocObjs(http.ResponseWriter) []interfaces.Document {
	var allDocs []interfaces.Document
	for _, doc := range m.documents {
		allDocs = append(allDocs, doc) // Store the document directly
	}
	return allDocs
}

// GetFullPath returns the full path of the mock document container.
func (m *mockDocumentContainer) GetFullPath() string {
	return m.name
}


func TestAddDatabase(t *testing.T) {
	factory := odb.NewFactory()
	owlDB := factory.CreateOwlDB()

	dbName := "testDB"
	mockDB := &mockDocumentContainer{}

	// Test adding a database
	if !owlDB.AddDatabase(dbName, mockDB) {
		t.Errorf("Expected to add database %s, but failed", dbName)
	}

	// Verify that the database can be retrieved
	retrievedDB := owlDB.GetDatabase(dbName)
	if retrievedDB == nil {
		t.Errorf("Expected to retrieve database %s, but got nil", dbName)
	}
}

func TestGetNonExistentDatabase(t *testing.T) {
	factory := odb.NewFactory()
	owlDB := factory.CreateOwlDB()

	dbName := "nonExistentDB"
	retrievedDB := owlDB.GetDatabase(dbName)
	if retrievedDB != nil {
		t.Errorf("Expected to retrieve nil for non-existent database %s, but got a valid database", dbName)
	}
}

func TestDeleteDatabase(t *testing.T) {
	factory := odb.NewFactory()
	owlDB := factory.CreateOwlDB()

	dbName := "testDB"
	mockDB := &mockDocumentContainer{}

	// Add a database first
	owlDB.AddDatabase(dbName, mockDB)

	// Delete the database
	owlDB.DeleteDatabase(dbName)

	// Verify that the database cannot be retrieved
	retrievedDB := owlDB.GetDatabase(dbName)
	if retrievedDB != nil {
		t.Errorf("Expected to retrieve nil for deleted database %s, but got a valid database", dbName)
	}
}

func TestNewServeMux(t *testing.T) {
	factory := odb.NewFactory()
	owlDB := factory.CreateOwlDB()

	routeFunc := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}
	authFunc := func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}

	mux := owlDB.NewServeMux(routeFunc, authFunc)

	// Test the route
	req := httptest.NewRequest(http.MethodGet, "/v1/", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected status %d, got %d", http.StatusOK, rec.Code)
	}

	// Test the auth route
	req = httptest.NewRequest(http.MethodGet, "/auth", nil)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("Expected status %d, got %d", http.StatusUnauthorized, rec.Code)
	}
}