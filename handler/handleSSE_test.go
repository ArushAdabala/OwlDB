package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertoken"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

func TestHandleColl(t *testing.T) {
	type checkFunc func(*testing.T, *httptest.ResponseRecorder)
	check := func(fns ...checkFunc) []checkFunc { return fns }

	type tokenResponse struct {
		Token string `json:"token"`
	}

	hasStatus := func(wantCode int) checkFunc {
		return func(t *testing.T, rec *httptest.ResponseRecorder) {
			if rec.Code != wantCode {
				t.Errorf("got status = %d %s; want %d %s",
					rec.Code, http.StatusText(rec.Code),
					wantCode, http.StatusText(wantCode))
			}
		}
	}

	hasHeader := func(key, want string) checkFunc {
		return func(t *testing.T, rec *httptest.ResponseRecorder) {
			if got := rec.Result().Header.Get(key); got != want {
				t.Errorf("got header %s = %q; want %q", key, got, want)
			}
		}
	}

	hasTokenBody := func() checkFunc {
		return func(t *testing.T, rec *httptest.ResponseRecorder) {
			var tr tokenResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &tr); err != nil {
				t.Errorf("error decoding response body: %v", err)
				return
			}
			if tr.Token == "" {
				t.Errorf("response body has no token")
			}
		}
	}

	hasNoBody := func() checkFunc {
		return func(t *testing.T, rec *httptest.ResponseRecorder) {
			if rec.Body.Len() != 0 {
				t.Errorf("got body = %q; want no body", rec.Body.String())
			}
		}
	}

	// Create a factory and UserTokenMap for testing
	factory := skiplist.NewFactory[string, string]()
	utm := usertoken.NewFactory().CreateUserTokenMap(factory)
	auth := &Auth{
		usertokenmap: utm,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/auth", auth.handleAuth)

	tests := []struct {
		name   string
		method string
		uri    string
		body   io.Reader
		checks []checkFunc
	}{
		{
			name:   "OPTIONS request",
			method: http.MethodOptions,
			uri:    "/auth",
			checks: check(
				hasHeader("Access-Control-Allow-Origin", "*"),
				hasHeader("Allow", "POST, DELETE"),
				hasHeader("Access-Control-Allow-Methods", "POST, DELETE"),
				hasHeader("Access-Control-Allow-Headers", "Content-Type, Authorization"),
				hasNoBody(),
				hasStatus(http.StatusOK),
			),
		},
		{
			name:   "POST request - valid username",
			method: http.MethodPost,
			uri:    "/auth",
			body:   strings.NewReader(`{ "username": "rixner" }`),
			checks: check(
				hasHeader("Access-Control-Allow-Origin", "*"),
				hasHeader("Content-Type", "application/json"),
				hasTokenBody(),
				hasStatus(http.StatusOK),
			),
		},
		{
			name:   "POST request - invalid JSON",
			method: http.MethodPost,
			uri:    "/auth",
			body:   strings.NewReader(`{ username: "invalid" }`),
			checks: check(
				hasHeader("Access-Control-Allow-Origin", "*"),
				hasStatus(http.StatusBadRequest),
			),
		},
		{
			name:   "DELETE request - without token",
			method: http.MethodDelete,
			uri:    "/auth",
			checks: check(
				hasHeader("Access-Control-Allow-Origin", "*"),
				hasStatus(http.StatusUnauthorized),
			),
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			req := httptest.NewRequest(tt.method, tt.uri, tt.body)
			mux.ServeHTTP(rec, req)
			for _, check := range tt.checks {
				check(t, rec)
			}
		})
	}
}
