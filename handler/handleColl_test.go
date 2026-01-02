package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/collection"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

func newTestCollectionHandler(doc containers.Document, coll containers.DocumentContainer, body []byte, path string) *CollectionHandler {
	docSLFactory := skiplist.NewFactory[string, containers.Document]()
	containerSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()

	eventManagerFactory := NewEventManagerFactory()
	eventManager := eventManagerFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	docFactory := document.NewFactory()
	collFactory := collection.NewFactory()

	return NewCollectionHandler(
		docSLFactory,
		containerSLFactory,
		doc,
		coll,
		docFactory,
		collFactory,
		body,
		*eventManager,
		"testuser",
		"/schema/path",
	)
}

func TestHandleColl_CreateCollection(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	coll := collFactory.CreateCollection("/testdoc/testcoll", skiplist.NewFactory[string, containers.Document]())

	w, req := makeRequest(t, http.MethodPut, "/testdoc/testcoll", nil)
	handler := newTestCollectionHandler(doc, coll, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code 201 Created, got %d", resp.StatusCode)
	}

	if doc.GetCollection("testcoll") == nil {
		t.Error("Collection 'testcoll' should exist in document 'testdoc'")
	}

	var jsonResponse map[string]string
	err := json.Unmarshal(body, &jsonResponse)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
	}

	if jsonResponse["uri"] != "/testdoc/testcoll" {
		t.Errorf("Expected URI to match '/testdoc/testcoll', got '%s'", jsonResponse["uri"])
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", resp.Header.Get("Content-Type"))
	}
	if resp.Header.Get("Access-Control-Allow-Origin") != "*" {
		t.Errorf("Expected Access-Control-Allow-Origin '*', got '%s'", resp.Header.Get("Access-Control-Allow-Origin"))
	}
}

func TestHandleColl_CreateCollectionAlreadyExists(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	coll := collFactory.CreateCollection("/testdoc/testcoll", skiplist.NewFactory[string, containers.Document]())
	doc.AddCollection("testcoll", coll)

	w, req := makeRequest(t, http.MethodPut, "/testdoc/testcoll", nil)
	handler := newTestCollectionHandler(doc, coll, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code 400 Bad Request, got %d", resp.StatusCode)
	}

	expectedError := `{"error":"unable to create collection testcoll: exists"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", resp.Header.Get("Content-Type"))
	}
}

func TestHandleColl_DeleteCollection(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	coll := collFactory.CreateCollection("/testdoc/testcoll", skiplist.NewFactory[string, containers.Document]())
	doc.AddCollection("testcoll", coll)

	w, req := makeRequest(t, http.MethodDelete, "/testdoc/testcoll", nil)
	handler := newTestCollectionHandler(doc, coll, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200 OK, got %d", resp.StatusCode)
	}

	if doc.GetCollection("testcoll") != nil {
		t.Error("Collection 'testcoll' should be deleted from document 'testdoc'")
	}
}

func TestHandleColl_DeleteNonExistentCollection(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	w, req := makeRequest(t, http.MethodDelete, "/testdoc/nonexistentcoll", nil)
	handler := newTestCollectionHandler(doc, nil, nil, "/testdoc/nonexistentcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code 404 Not Found, got %d", resp.StatusCode)
	}

	expectedError := `{"error":"Document does not exist"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
	}
}

func TestHandleColl_GetCollection_NotFound(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	w, req := makeRequest(t, http.MethodGet, "/testdoc/nonexistentcoll", nil)
	handler := newTestCollectionHandler(doc, nil, nil, "/testdoc/nonexistentcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code 404 Not Found, got %d", resp.StatusCode)
	}

	expectedError := `{"error":"not found"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
	}
}

func TestHandleColl_GetCollection_Success(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	collSLFactory := skiplist.NewFactory[string, containers.Document]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	coll := collFactory.CreateCollection("/testdoc/testcoll", collSLFactory)
	doc.AddCollection("testcoll", coll)

	docContentFactory := document.NewFactory()
	doc1 := docContentFactory.CreateDocument([]byte(`{"name":"doc1"}`), "/testdoc/testcoll/doc1", "/testdoc/testcoll/doc1", "testuser", skiplist.NewFactory[string, containers.DocumentContainer]())
	doc2 := docContentFactory.CreateDocument([]byte(`{"name":"doc2"}`), "/testdoc/testcoll/doc2", "/testdoc/testcoll/doc2", "testuser", skiplist.NewFactory[string, containers.DocumentContainer]())
	coll.AddDocument("doc1", doc1)
	coll.AddDocument("doc2", doc2)

	w, req := makeRequest(t, http.MethodGet, "/testdoc/testcoll", nil)
	handler := newTestCollectionHandler(doc, coll, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200 OK, got %d", resp.StatusCode)
	}

	var documents []containers.DocContent
	err := json.Unmarshal(body, &documents)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
	}

	if len(documents) != 2 {
		t.Errorf("Expected 2 documents in collection, got %d", len(documents))
	}

	if resp.Header.Get("Content-Type") != "application/json" {
		t.Errorf("Expected Content-Type 'application/json', got '%s'", resp.Header.Get("Content-Type"))
	}
}

func TestHandleColl_InvalidMethod(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	coll := collFactory.CreateCollection("/testdoc/testcoll", skiplist.NewFactory[string, containers.Document]())
	doc.AddCollection("testcoll", coll)

	w, req := makeRequest(t, http.MethodPatch, "/testdoc/testcoll", nil) // Assuming PATCH is not allowed on collections
	handler := newTestCollectionHandler(doc, coll, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code 405 Method Not Allowed, got %d", resp.StatusCode)
	}

	expectedError := `{"error":"Method not allowed"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
	}
}

func TestHandleColl_CreateCollection_InvalidName(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	invalidColl := collFactory.CreateCollection("/testdoc/invalid/coll", skiplist.NewFactory[string, containers.Document]())

	w, req := makeRequest(t, http.MethodPut, "/testdoc/invalid/coll", nil)
	handler := newTestCollectionHandler(doc, invalidColl, nil, "/testdoc/invalid/coll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code 400 Bad Request, got %d", resp.StatusCode)
	}

	expectedError := `{"error":"invalid collection name"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
	}
}

func TestHandleColl_GetCollection_Empty(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	collFactory := collection.NewFactory()
	coll := collFactory.CreateCollection("/testdoc/testcoll", skiplist.NewFactory[string, containers.Document]())
	doc.AddCollection("testcoll", coll)

	w, req := makeRequest(t, http.MethodGet, "/testdoc/testcoll", nil)
	handler := newTestCollectionHandler(doc, coll, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200 OK, got %d", resp.StatusCode)
	}

	expectedResponse := `[]`
	if !jsonEqual(body, expectedResponse) {
		t.Errorf("Expected response %s, got %s", expectedResponse, string(body))
	}
}

func TestHandleColl_CreateCollection_MethodNotAllowed(t *testing.T) {
	docSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	docFactory := document.NewFactory()
	doc := docFactory.CreateDocument([]byte(`{"key":"value"}`), "/testdoc", "/testdoc", "testuser", docSLFactory)

	w, req := makeRequest(t, http.MethodPost, "/testdoc/testcoll", nil) // Assuming POST is not allowed on collections
	handler := newTestCollectionHandler(doc, nil, nil, "/testdoc/testcoll")

	handler.handleColl(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code 405 Method Not Allowed, got %d", resp.StatusCode)
	}

	expectedError := `{"error":"Method not allowed"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
	}
}
