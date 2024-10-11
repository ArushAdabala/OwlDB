package main

import (
	"encoding/json"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/handler"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/owlDB"
)

type putResponse struct {
	uri map[string]string
}

type documentResponse map[string]any

func TestDatabaseCreation(t *testing.T) {
	handler := handler.New(owlDB.NewFactory(), database.NewDBFactory(), document.NewDocFactory())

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

	var createResult putResponse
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
}

// Tests that trying to create a database which has already been created fails
func TestDatabaseCreationFail(t *testing.T) {
	handler := handler.New(owlDB.NewFactory(), database.NewDBFactory(), document.NewDocFactory())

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

	var createResult putResponse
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

	createResult2 := string(body)
	if createResult2 != "\"unable to create database group50: exists\"" {
		t.Errorf("Expected value \"unable to create database group50: exists\" but got %s", createResult2)
	}
}

// Tests that calling PUT on a database and document and then calling GET on the document passes
func TestDatabaseGet(t *testing.T) {
	handler := handler.New(owlDB.NewFactory(), database.NewDBFactory(), document.NewDocFactory())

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

	var createResult putResponse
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

	// Putting a document into the database
	req = httptest.NewRequest("PUT", "/v1/group50/adoc", strings.NewReader(`{}`))
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, req)
	resp = w.Result()

	// Check the status code
	if resp.StatusCode != 201 {
		t.Errorf("Expected status code 201 but got %d", w.Code)
	}

	// Check the response body
	body, err = io.ReadAll(resp.Body)
	if err != nil {
		t.Errorf("Error reading response body: %v", err)
	}

	var createDocResult putResponse
	err = json.Unmarshal(body, &createDocResult.uri)
	if err != nil {
		t.Errorf("Error unmarshalling response body: %v", err)
	}

	// Make sure map is correct
	for name, uri := range createDocResult.uri {
		if name != "uri" {
			t.Errorf("Expected key value \"uri\" but got %s", name)
		}
		if uri != "/v1/group50/adoc" {
			t.Errorf("Expected value \"/v1/group50/adoc\" but got %s", uri)
		}
	}

	// Retrieve the document list
	getreq := httptest.NewRequest("GET", "/v1/group50/", nil)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, getreq)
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

	var retrieveAllResult []documentResponse
	err = json.Unmarshal(body, &retrieveAllResult)
	if err != nil {
		t.Errorf("Error unmarshalling response body: %v", err)
	}

	// Check number of documents
	if len(retrieveAllResult) != 1 {
		t.Errorf("Expected 1 document but got %d", len(retrieveAllResult))
	}

	// Check document path
	if retrieveAllResult[0]["path"] != "/adoc" {
		t.Errorf("Expected path %s but got %s", "/adoc", retrieveAllResult[0]["path"])
	}

	// Check document contents
	jsonVal, err := jsondata.NewJSONValue(retrieveAllResult[0]["doc"])
	if err != nil {
		t.Errorf("Error creating new JSON value with doc field")
	}
	reqbody, err2 := io.ReadAll(getreq.Body)
	if err2 != nil {
		t.Errorf("Error unmarshalling request body: %v", err)
	}
	jsonComp, err3 := jsondata.NewJSONValue(reqbody)
	if err3 != nil {
		t.Errorf("Error creating new JSON value with request body")
	}
	if !jsonVal.Equal(jsonComp) {
		t.Errorf("Did not get expected document contents value")
	}
}
