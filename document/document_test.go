package document

// import (
// 	"encoding/json"
// 	"io"
// 	"net/http/httptest"
// 	"strings"
// 	"testing"

// 	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
// 	"github.com/RICE-COMP318-FALL24/owldb-p1group50/handler"
// 	"github.com/RICE-COMP318-FALL24/owldb-p1group50/owlDB"
// )

// type putResponse struct {
// 	uri map[string]string
// }

// type documentResponse struct {
// 	path     map[string]string
// 	doc      map[string]map[string]string
// 	metadata metadataResponse
// }

// type metadataResponse struct {
// 	CreatedBy      string
// 	CreatedAt      int
// 	LastModifiedBy string
// 	LastModifiedAt int
// }

// func TestDocumentPut(t *testing.T) {
// 	handler := handler.New(owlDB.NewFactory(), database.NewFactory(), NewFactory())

// 	// Create a new database
// 	req := httptest.NewRequest("PUT", "/v1/group50", strings.NewReader(`test database`))
// 	w := httptest.NewRecorder()
// 	handler.ServeHTTP(w, req)
// 	resp := w.Result()

// 	// Check the status code
// 	if resp.StatusCode != 201 {
// 		t.Errorf("Expected status code 201 but got %d", w.Code)
// 	}

// 	// Check the response body
// 	body, err := io.ReadAll(resp.Body)
// 	if err != nil {
// 		t.Errorf("Error reading response body: %v", err)
// 	}

// 	var createResult putResponse
// 	err = json.Unmarshal(body, &createResult.uri)
// 	if err != nil {
// 		t.Errorf("Error unmarshalling response body: %v", err)
// 	}

// 	// Make sure map is correct
// 	for name, uri := range createResult.uri {
// 		if name != "uri" {
// 			t.Errorf("Expected key value \"uri\" but got %s", name)
// 		}
// 		if uri != "/v1/group50" {
// 			t.Errorf("Expected value \"/v1/group50\" but got %s", uri)
// 		}
// 	}

// 	req = httptest.NewRequest("PUT", "/v1/group50/adoc", nil)
// 	w = httptest.NewRecorder()
// 	handler.ServeHTTP(w, req)
// 	resp = w.Result()

// 	// Check the status code
// 	if resp.StatusCode != 201 {
// 		t.Errorf("Expected status code 201 but got %d", w.Code)
// 	}

// 	// Check the response body
// 	body, err = io.ReadAll(resp.Body)
// 	if err != nil {
// 		t.Errorf("Error reading response body: %v", err)
// 	}

// 	var docResult putResponse
// 	err = json.Unmarshal(body, &docResult.uri)
// 	if err != nil {
// 		t.Errorf("Error unmarshalling response body: %v", err)
// 	}

// 	// Make sure map is correct
// 	for name, uri := range docResult.uri {
// 		if name != "uri" {
// 			t.Errorf("Expected key value \"uri\" but got %s", name)
// 		}
// 		if uri != "/v1/group50/adoc" {
// 			t.Errorf("Expected value \"/v1/group50/adoc\" but got %s", uri)
// 		}
// 	}
// }

// func TestDocPutInvalidSlash(t *testing.T) {
// 	handler := handler.New(owlDB.NewFactory(), database.NewFactory(), NewFactory())

// 	// Create a new database
// 	req := httptest.NewRequest("PUT", "/v1/group50", strings.NewReader(`test database`))
// 	w := httptest.NewRecorder()
// 	handler.ServeHTTP(w, req)
// 	resp := w.Result()

// 	// Check the status code
// 	if resp.StatusCode != 201 {
// 		t.Errorf("Expected status code 201 but got %d", w.Code)
// 	}

// 	// Check the response body
// 	body, err := io.ReadAll(resp.Body)
// 	if err != nil {
// 		t.Errorf("Error reading response body: %v", err)
// 	}

// 	var createResult putResponse
// 	err = json.Unmarshal(body, &createResult.uri)
// 	if err != nil {
// 		t.Errorf("Error unmarshalling response body: %v", err)
// 	}

// 	// Make sure map is correct
// 	for name, uri := range createResult.uri {
// 		if name != "uri" {
// 			t.Errorf("Expected key value \"uri\" but got %s", name)
// 		}
// 		if uri != "/v1/group50" {
// 			t.Errorf("Expected value \"/v1/group50\" but got %s", uri)
// 		}
// 	}

// 	req = httptest.NewRequest("PUT", "/v1/group50/adoc/", nil)
// 	w = httptest.NewRecorder()
// 	handler.ServeHTTP(w, req)
// 	resp = w.Result()

// 	// Check the status code
// 	if resp.StatusCode != 400 {
// 		t.Errorf("Expected status code 400 but got %d", w.Code)
// 	}

// 	// Check the response body
// 	body, err = io.ReadAll(resp.Body)
// 	if err != nil {
// 		t.Errorf("Error reading response body: %v", err)
// 	}

// 	docResult := string(body)
// 	if docResult != "\"unable to create collection: bad resource path\"" {
// 		t.Errorf("Expected \"unable to create collection: bad resource path\" but got: %s", docResult)
// 	}

// }
