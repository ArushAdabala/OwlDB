package database

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
)

type databaseResponse map[string]*document.Document

func TestDatabaseCreation(t *testing.T) {
	handler := New()

	// Create a new database
	req := httptest.NewRequest("POST", "/todos", strings.NewReader(`test todo`))
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp := w.Result()

	// Check the status code
	if resp.StatusCode != 201 {
		t.Errorf("Expected status code 201 but got %d", w.Code)
	}

	// Check the response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Error reading response body: %v", err)
	}

	var createResult databaseResponse
	err = json.Unmarshal(body, &createResult)
	if err != nil {
		t.Errorf("Error unmarshalling response body: %v", err)
	}

	// Make sure description is correct
	// if createResult.Description != "test todo" {
	// 	t.Errorf("Expected value \"test todo\" but got %s", createResult.Description)
	// }

	// Retrieve the ToDo list
	req = httptest.NewRequest("GET", "/todos", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp = w.Result()

	// Check the status code
	if resp.StatusCode != 200 {
		t.Errorf("Expected status code 200 but got %d", resp.StatusCode)
	}

	// Check the response body
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Error reading response body: %v", err)
	}

	var retrieveAllResult []databaseResponse
	err = json.Unmarshal(body, &retrieveAllResult)
	if err != nil {
		t.Errorf("Error unmarshalling response body: %v", err)
	}

	// Check number of todos
	if len(retrieveAllResult) != 1 {
		t.Errorf("Expected 1 ToDo but got %d", len(retrieveAllResult))
	}

	// Check todo id matches create response
	// if retrieveAllResult[0].Id != createResult.Id {
	// 	t.Errorf("Expected ID %d but got %d", createResult.Id, retrieveAllResult[0].Id)
	// }

	// Check todo description
	// if retrieveAllResult[0].Description != "test todo" {
	// 	t.Errorf("Expected value \"test todo\" but got %s", retrieveAllResult[0].Description)
	// }
}
