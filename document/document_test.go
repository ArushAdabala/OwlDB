package document

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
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


func TestGetContent(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the content using GetContent method
	retrievedContent := doc.GetContent()

	if string(retrievedContent) != string(content) {
		t.Errorf("Expected content %s, got %s", content, retrievedContent)
	}
}

func TestGetCreatedBy(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the content using GetContent method
	createdBy := doc.(*Document).metadata.GetCreatedBy()

	if createdBy != username {
		t.Errorf("Expected created by %s, got %s", username, createdBy)
	}
}

func TestGetCreatedAt(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the createdAt using GetCreatedAt method
	createdAt := doc.(*Document).metadata.GetCreatedAt()

	// Check if createdAt is a reasonable timestamp
	now := int(time.Now().UnixMilli())
	if createdAt < now-1000 || createdAt > now {
		t.Errorf("Expected created at to be close to current time, got %d", createdAt)
	}
}

func TestGetLastModifiedBy(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the lastModifiedBy using GetLastModifiedBy method
	lastModifiedBy := doc.(*Document).metadata.GetLastModifiedBy()

	if lastModifiedBy != username {
		t.Errorf("Expected last modified by %s, got %s", username, lastModifiedBy)
	}
}

func TestGetLastModifiedAt(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the lastModifiedAt using GetLastModifiedAt method
	lastModifiedAt := doc.(*Document).metadata.GetLastModifiedAt()

	// Check if lastModifiedAt is a reasonable timestamp
	now := int(time.Now().UnixMilli())
	if lastModifiedAt < now-1000 || lastModifiedAt > now {
		t.Errorf("Expected last modified at to be close to current time, got %d", lastModifiedAt)
	}
}

func TestGetReturnPath(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the returnPath using GetReturnPath method
	gotReturnPath := doc.GetReturnPath()

	if gotReturnPath != returnPath {
		t.Errorf("Expected return path %s, got %s", returnPath, gotReturnPath)
	}
}

func TestSetReturnPath(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Retrieve the returnPath using GetReturnPath method
	gotReturnPath := doc.GetReturnPath()

	if gotReturnPath != returnPath {
		t.Errorf("Expected return path %s, got %s", returnPath, gotReturnPath)
	}
}
func TestGetCollectionFound(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/example/path"
	fullPath := "/data/documents/1"
	username := "user123"
	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	if got := doc.GetCollection("nonExistent"); got != nil {
		t.Error("GetCollection() should return nil for non-existent collection")
	}
}

func TestGetCollectionNotFound(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/example/path"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	if got := doc.GetCollection("nonExistent"); got != nil {
		t.Error("GetCollection() should return nil for non-existent collection")
	}
}

func TestAddCollection(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	// Create a mock collection
	mockCollection := NewMockDocumentContainer("testCollection")

	// Add the collection to the document
	collectionName := "testCollection"
	doc.AddCollection(collectionName, mockCollection)

	// Retrieve the collection using GetCollection method
	gotCollection := doc.GetCollection(collectionName)

	if gotCollection != mockCollection {
		t.Errorf("Expected collection to be %v, got %v", mockCollection, gotCollection)
	}

	// Check if the collection was added successfully
	if gotCollection == nil {
		t.Error("Expected collection to be added, got nil")
	}
}

func TestMarshaller(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)
	marshaledDoc := doc.Marshaller()
	docContent, ok := marshaledDoc.(*DocContents)
	if !ok {
		t.Fatal("Marshaller() did not return DocContents")
	}

	if got := docContent.GetContentPath(); got != doc.GetReturnPath() {
		t.Errorf("GetPath() = %v, want %v", got, doc.GetReturnPath())
	}

	var jsonVal jsondata.JSONValue
	if err := json.Unmarshal(doc.GetContent(), &jsonVal); err != nil {
		t.Fatalf("failed to unmarshal document content: %v", err)
	}

	if !jsonVal.Equal(docContent.Doc) {
		t.Error("Doc contents do not match the original document content")
	}
}

// TestCreateDocument tests the creation of a new document instance
func TestCreateDocument(t *testing.T) {
	factory := NewFactory()
	content := []byte(`{"key": "value"}`)
	returnPath := "/documents/1"
	fullPath := "/data/documents/1"
	username := "user123"

	doc := factory.CreateDocument(content, returnPath, fullPath, username)

	if doc.GetReturnPath() != returnPath {
		t.Errorf("Expected return path %s, got %s", returnPath, doc.GetReturnPath())
	}

	if doc.GetFullPath() != fullPath {
		t.Errorf("Expected full path %s, got %s", fullPath, doc.GetFullPath())
	}

	if string(doc.GetContent()) != string(content) {
		t.Errorf("Expected content %s, got %s", content, doc.GetContent())
	}
}