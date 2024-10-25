package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/collection"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

func TestDocumentHandler_handleDoc_PutMethod(t *testing.T) {
	body := []byte(`{"name": "Test Document", "content": "This is a test."}`)
	req, err := http.NewRequest(http.MethodPut, "/db/testdoc", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	collFactory := collection.NewFactory()
	dbFactory := database.NewFactory()

	db := dbFactory.CreateDatabase("/db", docslfactory)

	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, collFactory, docFactory, body, *em, "testuser", "")

	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)

	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %v, got %v", http.StatusCreated, rr.Code)
	}

	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response body: %v", err)
	}
	if response["uri"] != "/db/testdoc" {
		t.Errorf("Expected URI '/db/testdoc', got '%s'", response["uri"])
	}

	doc := db.GetDocObject("testdoc")
	if doc == nil {
		t.Errorf("Document was not added to the database")
	}
}

func TestDocumentHandler_handleDoc_PutMethod_DatabaseDoesNotExist(t *testing.T) {
	body := []byte(`{"name": "Test Document", "content": "This is a test."}`)
	req, err := http.NewRequest(http.MethodPut, "/nonexistentdb/testdoc", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	collFactory := collection.NewFactory()

	var db containers.DocumentContainer = nil

	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, collFactory, docFactory, body, *em, "testuser", "")

	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/nonexistentdb/testdoc")
	req = req.WithContext(ctx)

	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %v, got %v", http.StatusNotFound, rr.Code)
	}
}

func TestDocumentHandler_handleDoc_PutMethod_DocumentExists_NoOverwrite(t *testing.T) {
	body := []byte(`{"name": "Updated Document", "content": "This is an updated test."}`)
	req, err := http.NewRequest(http.MethodPut, "/db/testdoc?mode=nooverwrite", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	collFactory := collection.NewFactory()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	existingBody := []byte(`{"name": "Existing Document", "content": "This is an existing document."}`)
	existingDoc := docFactory.CreateDocument(existingBody, "/db/testdoc", "/db/testdoc", "testuser", containerslfactory)
	db.AddDocument("testdoc", existingDoc)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, existingDoc, collFactory, docFactory, body, *em, "testuser", "")

	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)

	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusConflict {
		t.Errorf("Expected status %v, got %v", http.StatusConflict, rr.Code)
	}

	doc := db.GetDocObject("testdoc")
	if !bytes.Equal(doc.GetContent(), existingBody) {
		t.Errorf("Document was overwritten when it should not have been")
	}
}

func TestDocumentHandler_handleDoc_PutMethod_DocumentExists_Overwrite(t *testing.T) {
	body := []byte(`{"name": "Updated Document", "content": "This is an updated test."}`)
	req, err := http.NewRequest(http.MethodPut, "/db/testdoc?mode=overwrite", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	collFactory := collection.NewFactory()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	existingBody := []byte(`{"name": "Existing Document", "content": "This is an existing document."}`)
	existingDoc := docFactory.CreateDocument(existingBody, "/db/testdoc", "/db/testdoc", "testuser", containerslfactory)
	db.AddDocument("testdoc", existingDoc)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, existingDoc, collFactory, docFactory, body, *em, "testuser", "")

	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)

	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %v, got %v", http.StatusOK, rr.Code)
	}

	doc := db.GetDocObject("testdoc")
	if !bytes.Equal(doc.GetContent(), body) {
		t.Errorf("Document was not overwritten when it should have been")
	}
}

func TestDocumentHandler_handleDoc_GetMethod_DocumentDoesNotExist(t *testing.T) {
	req, err := http.NewRequest(http.MethodGet, "/db/nonexistentdoc", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, nil, nil, nil, *em, "testuser", "")

	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/nonexistentdoc")
	req = req.WithContext(ctx)

	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %v, got %v", http.StatusNotFound, rr.Code)
	}
}

func TestDocumentHandler_handleDoc_DeleteMethod_DocumentDoesNotExist(t *testing.T) {
	req, err := http.NewRequest(http.MethodDelete, "/db/nonexistentdoc", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)
	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, nil, nil, nil, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/nonexistentdoc")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %v, got %v", http.StatusNotFound, rr.Code)
	}
}

func TestDocumentHandler_handleDoc_PatchMethod(t *testing.T) {
	patchBody := []byte(`[{"op": "ObjectAdd", "path": "/newField", "value": "newValue"}]`)
	req, err := http.NewRequest(http.MethodPatch, "/db/testdoc", bytes.NewReader(patchBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	existingBody := []byte(`{"name": "Existing Document", "content": "This is an existing document."}`)
	existingDoc := docFactory.CreateDocument(existingBody, "/db/testdoc", "/db/testdoc", "testuser", containerslfactory)
	db.AddDocument("testdoc", existingDoc)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, existingDoc, nil, docFactory, nil, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusOK {
		t.Errorf("Expected status %v, got %v", http.StatusOK, rr.Code)
	}

	doc := db.GetDocObject("testdoc")
	var content map[string]interface{}
	err = json.Unmarshal(doc.GetContent(), &content)
	if err != nil {
		t.Errorf("Failed to unmarshal document content: %v", err)
	}
	if content["newField"] != "newValue" {
		t.Errorf("Document was not patched correctly")
	}
}

func TestDocumentHandler_handleDoc_PatchMethod_InvalidPatch(t *testing.T) {
	patchBody := []byte(`[{"path": "/newField", "value": "newValue"}]`)
	req, err := http.NewRequest(http.MethodPatch, "/db/testdoc", bytes.NewReader(patchBody))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)
	existingBody := []byte(`{"name": "Existing Document", "content": "This is an existing document."}`)
	existingDoc := docFactory.CreateDocument(existingBody, "/db/testdoc", "/db/testdoc", "testuser", containerslfactory)
	db.AddDocument("testdoc", existingDoc)
	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, existingDoc, nil, docFactory, nil, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %v, got %v", http.StatusBadRequest, rr.Code)
	}
}

func TestDocumentHandler_handleDoc_PostMethod(t *testing.T) {
	body := []byte(`{"name": "Test Document", "content": "This is a test."}`)
	req, err := http.NewRequest(http.MethodPost, "/db/", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)
	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, nil, docFactory, body, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusCreated {
		t.Errorf("Expected status %v, got %v", http.StatusCreated, rr.Code)
	}

	var response map[string]string
	err = json.Unmarshal(rr.Body.Bytes(), &response)
	if err != nil {
		t.Errorf("Failed to parse response body: %v", err)
	}
	uri, exists := response["uri"]
	if !exists || uri == "" {
		t.Errorf("Expected URI in response, got '%v'", response)
	}

	name := strings.TrimPrefix(uri, "/db/")
	doc := db.GetDocObject(name)
	if doc == nil {
		t.Errorf("Document was not added to the database")
	}
}

func TestDocumentHandler_handleDoc_PostMethod_DatabaseDoesNotExist(t *testing.T) {
	body := []byte(`{"name": "Test Document", "content": "This is a test."}`)
	req, err := http.NewRequest(http.MethodPost, "/nonexistentdb/", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()

	var db containers.DocumentContainer = nil

	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	docFactory := document.NewFactory()
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)

	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, nil, docFactory, body, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/nonexistentdb/")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Errorf("Expected status %v, got %v", http.StatusNotFound, rr.Code)
	}
}

func TestDocumentHandler_handleDoc_MethodNotAllowed(t *testing.T) {
	req, err := http.NewRequest(http.MethodOptions, "/db/testdoc", nil)
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)
	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, nil, nil, nil, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected status %v, got %v", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestDocumentHandler_handleDoc_PutMethod_InvalidJSON(t *testing.T) {
	body := []byte(`{"name": "Test Document", "content": "This is a test."`)
	req, err := http.NewRequest(http.MethodPut, "/db/testdoc", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}

	rr := httptest.NewRecorder()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*Subscriber]()
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/db", docslfactory)
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(eventslfactory)
	dochandler := NewDocumentHandler(docslfactory, containerslfactory, db, nil, nil, nil, body, *em, "testuser", "")
	ctx := context.WithValue(req.Context(), ContextFullPath("fullPath"), "/db/testdoc")
	req = req.WithContext(ctx)
	dochandler.handleDoc(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Errorf("Expected status %v, got %v", http.StatusBadRequest, rr.Code)
	}
}
