package odb_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odb"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
)

type mockDocumentContainer struct{}

func (m *mockDocumentContainer) SomeMethod() {} // Implement necessary methods for interfaces.DocumentContainer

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