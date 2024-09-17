package database_test

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/https"
	// "github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
)

type databaseResponse struct {
	uri map[string]string
}

func TestDatabaseCreation(t *testing.T) {
	handler := https.New()

	// Create a new database
	req := httptest.NewRequest("PUT", "/v1/group50", strings.NewReader(`test database`))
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
	err = json.Unmarshal(body, &createResult.uri)
	if err != nil {
		t.Errorf("Error unmarshalling response body: %v", err)
	}

	// Make sure map is correct
	for name, uri := range createResult.uri {
		if name != "uri" {
			t.Errorf("Expected key value \"uri\" but got %s", name)
		}
		if uri != "/v1/group50" {
			t.Errorf("Expected value \"/v1/group50\" but got %s", uri)
		}
	}

	// // Retrieve the ToDo list
	// req = httptest.NewRequest("GET", "/todos", nil)
	// w = httptest.NewRecorder()
	// handler.ServeHTTP(w, req)
	// resp = w.Result()

	// // Check the status code
	// if resp.StatusCode != 200 {
	// 	t.Errorf("Expected status code 200 but got %d", resp.StatusCode)
	// }

	// // Check the response body
	// body, err = io.ReadAll(resp.Body)
	// if err != nil {
	// 	t.Errorf("Error reading response body: %v", err)
	// }

	// var retrieveAllResult []databaseResponse
	// err = json.Unmarshal(body, &retrieveAllResult)
	// if err != nil {
	// 	t.Errorf("Error unmarshalling response body: %v", err)
	// }

	// // Check number of todos
	// if len(retrieveAllResult) != 1 {
	// 	t.Errorf("Expected 1 ToDo but got %d", len(retrieveAllResult))
	// }

	// // Check todo id matches create response
	// // if retrieveAllResult[0].Id != createResult.Id {
	// // 	t.Errorf("Expected ID %d but got %d", createResult.Id, retrieveAllResult[0].Id)
	// // }

	// // Check todo description
	// // if retrieveAllResult[0].Description != "test todo" {
	// // 	t.Errorf("Expected value \"test todo\" but got %s", retrieveAllResult[0].Description)
	// // }
}

// Tests that trying to create a database which has already been created fails
func TestDatabaseCreationFail(t *testing.T) {
	handler := http.New()

	// Create a new database
	req := httptest.NewRequest("PUT", "/v1/group50", strings.NewReader(`test database`))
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
	err = json.Unmarshal(body, &createResult.uri)
	if err != nil {
		t.Errorf("Error unmarshalling response body: %v", err)
	}

	// Make sure map is correct
	for name, uri := range createResult.uri {
		if name != "uri" {
			t.Errorf("Expected key value \"uri\" but got %s", name)
		}
		if uri != "/v1/group50" {
			t.Errorf("Expected value \"/v1/group50\" but got %s", uri)
		}
	}

	// Attempt to create the database again
	req = httptest.NewRequest("PUT", "/v1/group50", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp = w.Result()

	// Check the status code
	if resp.StatusCode != 400 {
		t.Errorf("Expected status code 400 but got %d", w.Code)
	}

	// Check the response body
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Error reading response body: %v", err)
	}

	var createResult2 string
	createResult2 = string(body)
	if createResult2 != "\"unable to create database group50: exists\"" {
		t.Errorf("Expected value \"unable to create database group50: exists\" but got %s", createResult2)
	}
}
