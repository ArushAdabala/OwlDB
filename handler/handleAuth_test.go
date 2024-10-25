package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertoken"
)

func setupAuthHandler() *Auth {
	factory := skiplist.NewFactory[string, string]()
	utm := usertoken.NewFactory().CreateUserTokenMap(factory)
	auth := &Auth{
		usertokenmap: utm,
	}
	return auth
}

func performRequest(auth *Auth, method, uri string, body io.Reader, headers map[string]string) *httptest.ResponseRecorder {
	mux := http.NewServeMux()
	mux.HandleFunc("/auth", auth.handleAuth)
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(method, uri, body)
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	mux.ServeHTTP(rec, req)
	return rec
}

func TestHandleAuthOptions(t *testing.T) {
	auth := setupAuthHandler()
	rec := performRequest(auth, http.MethodOptions, "/auth", nil, nil)

	if rec.Code != http.StatusOK {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusOK, http.StatusText(http.StatusOK))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin":  "*",
		"Allow":                        "POST, DELETE",
		"Access-Control-Allow-Methods": "POST, DELETE",
		"Access-Control-Allow-Headers": "Content-Type, Authorization",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	if rec.Body.Len() != 0 {
		t.Errorf("got body = %q; want no body", rec.Body.String())
	}
}

func TestHandleAuthPost(t *testing.T) {
	auth := setupAuthHandler()
	body := strings.NewReader(`{ "username": "rixner" }`)
	rec := performRequest(auth, http.MethodPost, "/auth", body, nil)

	if rec.Code != http.StatusOK {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusOK, http.StatusText(http.StatusOK))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var tr struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tr); err != nil {
		t.Errorf("error decoding response body: %v", err)
		return
	}
	if tr.Token == "" {
		t.Errorf("response body has no token")
	}
}

func TestHandleAuthDeleteWithoutToken(t *testing.T) {
	auth := setupAuthHandler()
	rec := performRequest(auth, http.MethodDelete, "/auth", nil, nil)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
	}

	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("got header %s = %q; want %q", "Access-Control-Allow-Origin", got, "*")
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Missing or invalid bearer token"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthPostMissingUsername(t *testing.T) {
	auth := setupAuthHandler()
	body := strings.NewReader(`{}`)
	rec := performRequest(auth, http.MethodPost, "/auth", body, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Invalid JSON error"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthPostAdditionalFields(t *testing.T) {
	auth := setupAuthHandler()
	body := strings.NewReader(`{ "username": "rixner", "extra": "field" }`)
	rec := performRequest(auth, http.MethodPost, "/auth", body, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Invalid JSON error"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthPostInvalidJSON(t *testing.T) {
	auth := setupAuthHandler()
	body := strings.NewReader(`{ "username": "rixner",`) // Malformed JSON
	rec := performRequest(auth, http.MethodPost, "/auth", body, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "unable to parse body"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthPostEmptyBody(t *testing.T) {
	auth := setupAuthHandler()
	rec := performRequest(auth, http.MethodPost, "/auth", nil, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "unable to read body"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthPostNonJSON(t *testing.T) {
	auth := setupAuthHandler()
	body := strings.NewReader(`This is not JSON`)
	rec := performRequest(auth, http.MethodPost, "/auth", body, nil)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusBadRequest, http.StatusText(http.StatusBadRequest))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "unable to parse body"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthDeleteWithValidToken(t *testing.T) {
	auth := setupAuthHandler()
	// Setup: Add the valid token to the usertokenmap
	auth.usertokenmap.AddToken("testUser", "validToken")

	headers := map[string]string{
		"Authorization": "Bearer validToken",
	}
	rec := performRequest(auth, http.MethodDelete, "/auth", nil, headers)

	if rec.Code != http.StatusNoContent {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusNoContent, http.StatusText(http.StatusNoContent))
	}

	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("got header %s = %q; want %q", "Access-Control-Allow-Origin", got, "*")
	}

	if rec.Body.Len() != 0 {
		t.Errorf("got body = %q; want no body", rec.Body.String())
	}
}

func TestHandleAuthDeleteWithInvalidToken(t *testing.T) {
	auth := setupAuthHandler()
	headers := map[string]string{
		"Authorization": "Bearer invalidToken",
	}
	rec := performRequest(auth, http.MethodDelete, "/auth", nil, headers)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
	}

	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("got header %s = %q; want %q", "Access-Control-Allow-Origin", got, "*")
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Missing or invalid bearer token"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthDeleteWithMalformedAuthorization(t *testing.T) {
	auth := setupAuthHandler()
	headers := map[string]string{
		"Authorization": "invalidHeader",
	}
	rec := performRequest(auth, http.MethodDelete, "/auth", nil, headers)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
	}

	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("got header %s = %q; want %q", "Access-Control-Allow-Origin", got, "*")
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Missing or invalid bearer token"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthPostLongUsername(t *testing.T) {
	auth := setupAuthHandler()
	longUsername := strings.Repeat("a", 10000)
	body := strings.NewReader(`{ "username": "` + longUsername + `" }`)
	rec := performRequest(auth, http.MethodPost, "/auth", body, nil)

	if rec.Code != http.StatusOK {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusOK, http.StatusText(http.StatusOK))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var tr struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &tr); err != nil {
		t.Errorf("error decoding response body: %v", err)
		return
	}
	if tr.Token == "" {
		t.Errorf("response body has no token")
	}
}

func TestHandleAuthDeleteNoAuthorizationHeader(t *testing.T) {
	auth := setupAuthHandler()
	rec := performRequest(auth, http.MethodDelete, "/auth", nil, nil)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusUnauthorized, http.StatusText(http.StatusUnauthorized))
	}

	if got := rec.Result().Header.Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("got header %s = %q; want %q", "Access-Control-Allow-Origin", got, "*")
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Missing or invalid bearer token"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}

func TestHandleAuthMethodNotImplemented(t *testing.T) {
	auth := setupAuthHandler()
	rec := performRequest(auth, http.MethodPut, "/auth", nil, nil)

	if rec.Code != http.StatusForbidden {
		t.Errorf("got status = %d %s; want %d %s",
			rec.Code, http.StatusText(rec.Code),
			http.StatusForbidden, http.StatusText(http.StatusForbidden))
	}

	expectedHeaders := map[string]string{
		"Access-Control-Allow-Origin": "*",
		"Content-Type":                "application/json",
	}

	for key, expected := range expectedHeaders {
		if got := rec.Result().Header.Get(key); got != expected {
			t.Errorf("got header %s = %q; want %q", key, got, expected)
		}
	}

	var errResponse struct {
		Error string `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &errResponse); err != nil {
		t.Errorf("error decoding error response body: %v", err)
		return
	}
	expectedMessage := "Method not implemented"
	if !strings.Contains(errResponse.Error, expectedMessage) {
		t.Errorf("expected error message to contain %q, got %q", expectedMessage, errResponse.Error)
	}
}
