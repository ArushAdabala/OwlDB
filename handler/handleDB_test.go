package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"log/slog"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odb"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

func newTestDatabaseHandler(owldb odbInterface.OwlDB, db containers.DocumentContainer, body []byte, path string) *DatabaseHandler {
	docSLFactory := skiplist.NewFactory[string, containers.Document]()
	containerSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()

	eventManagerFactory := NewEventManagerFactory()
	eventManager := eventManagerFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	return NewDatabaseHandler(
		docSLFactory,
		containerSLFactory,
		owldb,
		db,
		body,
		nil,
		nil,
		*eventManager,
		"testuser",
		"/schema/path",
	)
}

func makeRequest(t *testing.T, method, url string, body []byte) (*httptest.ResponseRecorder, *http.Request) {
	reqBody := bytes.NewReader(body)
	req := httptest.NewRequest(method, url, reqBody)
	req.Header.Set("Content-Type", "application/json")
	req = req.WithContext(context.WithValue(req.Context(), ContextFullPath("fullPath"), url))
	w := httptest.NewRecorder()
	return w, req
}

func jsonEqual(a []byte, b string) bool {
	var o1 interface{}
	var o2 interface{}
	json.Unmarshal(a, &o1)
	json.Unmarshal([]byte(b), &o2)
	return o1 == o2
}

func TestHandleDB_CreateDatabase(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/testdb", skiplist.NewFactory[string, containers.Document]())

	w, req := makeRequest(t, http.MethodPut, "/testdb", nil)
	handler := newTestDatabaseHandler(owldb, db, nil, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code 201 Created, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_CreateDatabase: Unexpected status code", "expected", http.StatusCreated, "got", resp.StatusCode)
	}

	if owldb.GetDatabase("testdb") == nil {
		t.Error("Database 'testdb' should exist in OwlDB")
		slog.Error("TestHandleDB_CreateDatabase: Database 'testdb' does not exist in OwlDB")
	}

	var jsonResponse map[string]string
	err := json.Unmarshal(body, &jsonResponse)
	if err != nil {
		t.Errorf("Expected valid JSON response, got error: %v", err)
		slog.Error("TestHandleDB_CreateDatabase: Error unmarshalling JSON response", "error", err)
	}

	if jsonResponse["uri"] != "/testdb" {
		t.Errorf("Expected URI to match '/testdb', got '%s'", jsonResponse["uri"])
		slog.Error("TestHandleDB_CreateDatabase: Unexpected URI in response", "expected", "/testdb", "got", jsonResponse["uri"])
	}
}

func TestHandleDB_CreateDatabaseAlreadyExists(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/testdb", skiplist.NewFactory[string, containers.Document]())
	owldb.AddDatabase("testdb", db)

	w, req := makeRequest(t, http.MethodPut, "/testdb", nil)
	handler := newTestDatabaseHandler(owldb, db, nil, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code 400 Bad Request, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_CreateDatabaseAlreadyExists: Unexpected status code", "expected", http.StatusBadRequest, "got", resp.StatusCode)
	}

	expectedError := `{"error":"unable to create database testdb: exists"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
		slog.Error("TestHandleDB_CreateDatabaseAlreadyExists: Unexpected error message", "expected", expectedError, "got", string(body))
	}
}

func TestHandleDB_CreateDatabaseInvalidName(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/invalid/db", skiplist.NewFactory[string, containers.Document]())

	w, req := makeRequest(t, http.MethodPut, "/invalid/db", nil)
	handler := newTestDatabaseHandler(owldb, db, nil, "/invalid/db")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusBadRequest {
		t.Errorf("Expected status code 400 Bad Request, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_CreateDatabaseInvalidName: Unexpected status code", "expected", http.StatusBadRequest, "got", resp.StatusCode)
	}

	expectedError := `{"error":"invalid database name"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
		slog.Error("TestHandleDB_CreateDatabaseInvalidName: Unexpected error message", "expected", expectedError, "got", string(body))
	}
}

func TestHandleDB_DeleteDatabase(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/testdb", skiplist.NewFactory[string, containers.Document]())
	owldb.AddDatabase("testdb", db)

	w, req := makeRequest(t, http.MethodDelete, "/testdb", nil)
	handler := newTestDatabaseHandler(owldb, db, nil, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusNoContent {
		t.Errorf("Expected status code 204 No Content, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_DeleteDatabase: Unexpected status code", "expected", http.StatusNoContent, "got", resp.StatusCode)
	}

	if owldb.GetDatabase("testdb") != nil {
		t.Error("Database 'testdb' should be deleted from OwlDB")
		slog.Error("TestHandleDB_DeleteDatabase: Database 'testdb' was not deleted from OwlDB")
	}
}

func TestHandleDB_DeleteNonExistentDatabase(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	w, req := makeRequest(t, http.MethodDelete, "/nonexistentdb", nil)
	handler := newTestDatabaseHandler(owldb, nil, nil, "/nonexistentdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code 404 Not Found, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_DeleteNonExistentDatabase: Unexpected status code", "expected", http.StatusNotFound, "got", resp.StatusCode)
	}

	expectedError := `{"error":"not found"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
		slog.Error("TestHandleDB_DeleteNonExistentDatabase: Unexpected error message", "expected", expectedError, "got", string(body))
	}
}

func TestHandleDB_InvalidMethod(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/testdb", skiplist.NewFactory[string, containers.Document]())

	w, req := makeRequest(t, http.MethodPost, "/testdb", nil) // Assuming POST is not allowed on database

	handler := newTestDatabaseHandler(owldb, db, nil, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code 405 Method Not Allowed, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_InvalidMethod: Unexpected status code", "expected", http.StatusMethodNotAllowed, "got", resp.StatusCode)
	}

	expectedError := `{"error":"Method not allowed"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
		slog.Error("TestHandleDB_InvalidMethod: Unexpected error message", "expected", expectedError, "got", string(body))
	}
}

func TestHandleDB_GetDatabase_NotFound(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	w, req := makeRequest(t, http.MethodGet, "/nonexistentdb", nil)
	handler := newTestDatabaseHandler(owldb, nil, nil, "/nonexistentdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusNotFound {
		t.Errorf("Expected status code 404 Not Found, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_GetDatabase_NotFound: Unexpected status code", "expected", http.StatusNotFound, "got", resp.StatusCode)
	}

	expectedError := `{"error":"not found"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
		slog.Error("TestHandleDB_GetDatabase_NotFound: Unexpected error message", "expected", expectedError, "got", string(body))
	}
}

func TestHandleDB_GetDatabase_Success(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/testdb", skiplist.NewFactory[string, containers.Document]())
	owldb.AddDatabase("testdb", db)

	w, req := makeRequest(t, http.MethodGet, "/testdb", nil)
	handler := newTestDatabaseHandler(owldb, db, nil, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status code 200 OK, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_GetDatabase_Success: Unexpected status code", "expected", http.StatusOK, "got", resp.StatusCode)
	}

	expectedResponse := `[]`
	if !jsonEqual(body, expectedResponse) {
		t.Errorf("Expected response %s, got %s", expectedResponse, string(body))
		slog.Error("TestHandleDB_GetDatabase_Success: Unexpected response body", "expected", expectedResponse, "got", string(body))
	}
}

func TestHandleDB_CreateDatabase_InvalidJSON(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)
	dbFactory := database.NewFactory()
	db := dbFactory.CreateDatabase("/testdb", skiplist.NewFactory[string, containers.Document]())

	invalidJSON := []byte(`{invalid json}`)
	w, req := makeRequest(t, http.MethodPut, "/testdb", invalidJSON)
	handler := newTestDatabaseHandler(owldb, db, invalidJSON, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status code 201 Created even with invalid JSON, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_CreateDatabase_InvalidJSON: Unexpected status code", "expected", http.StatusCreated, "got", resp.StatusCode)
	}

	if owldb.GetDatabase("testdb") == nil {
		t.Error("Database 'testdb' should be created despite invalid JSON")
		slog.Error("TestHandleDB_CreateDatabase_InvalidJSON: Database 'testdb' was not created")
	}
}

func TestHandleDB_CreateDatabase_MethodNotAllowed(t *testing.T) {
	dbSLFactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	owldbFactory := odb.NewFactory()
	owldb := owldbFactory.CreateOwlDB(dbSLFactory).(*odb.OwlDB)

	w, req := makeRequest(t, http.MethodPost, "/testdb", nil)
	handler := newTestDatabaseHandler(owldb, nil, nil, "/testdb")

	handler.handleDB(w, req)

	resp := w.Result()
	body, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusMethodNotAllowed {
		t.Errorf("Expected status code 405 Method Not Allowed, got %d", resp.StatusCode)
		slog.Error("TestHandleDB_CreateDatabase_MethodNotAllowed: Unexpected status code", "expected", http.StatusMethodNotAllowed, "got", resp.StatusCode)
	}

	expectedError := `{"error":"Method not allowed"}`
	if !jsonEqual(body, expectedError) {
		t.Errorf("Expected error message %s, got %s", expectedError, string(body))
		slog.Error("TestHandleDB_CreateDatabase_MethodNotAllowed: Unexpected error message", "expected", expectedError, "got", string(body))
	}
}
