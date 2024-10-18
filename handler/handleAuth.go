// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertokeninterface"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// FIXED: There were issues with running tests when having login body file
const loginschema = `{
		"$schema": "http://json-schema.org/draft-07/schema#",
		"type": "object",
		"properties": {
		  "username": {
			"type": "string"
		  }
		},
		"required": ["username"],
		"additionalProperties": false
	  }`

// An Auth is a struct for carrying out authorization requests,
// and it contains a reference to the mapping of usernames to tokens in the system.
type Auth struct {
	usertokenmap usertokeninterface.TokenInterface
}

// handleAuth is a handler function which handles authorization requests.
// The url path should end with /auth, and the only acceptable methods are
// POST, DELETE, or OPTIONS.
func (a Auth) handleAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		// Handle OPTIONS requests. Allowable origins, methods, and handlers.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Allow", "POST, DELETE")
		w.Header().Set("Access-Control-Allow-Methods", "POST, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.WriteHeader(http.StatusOK)
	}

	// Header for all other requests
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	slog.Info("Headers have been set in auth")

	slog.Info("This is the requested method in auth", "r.method", r.Method)
	switch r.Method {
	case http.MethodPost:
		loginBody, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, `"unable to read body"`, http.StatusBadRequest)
			return
		}

		var jsonValue jsondata.JSONValue
		if err := json.Unmarshal(loginBody, &jsonValue); err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		slog.Info("Here is the unmarshalled login body", "loginBody", jsonValue)
		// FIXED: Below is all for login schema constant
		schemaCompiler := jsonschema.NewCompiler()
		if err := schemaCompiler.AddResource("loginschema.json", strings.NewReader(loginschema)); err != nil {
			slog.Error("failed to add login schema resource")
			http.Error(w, `"Internal server error"`, http.StatusInternalServerError)
			return
		}
		schema, err := schemaCompiler.Compile("loginschema.json")
		if err != nil {
			http.Error(w, "Failed to load schema", http.StatusBadRequest)
			return
		}
		slog.Info("This is the schema to validate against", "login schema", &schema)
		if err := jsonValue.Validate(schema); err != nil {
			slog.Error("Errored while validating login body", "error", err.Error())
			http.Error(w, "JSON validation error", http.StatusBadRequest)
			return
		}
		// FIXED: end of login schema fixes

		type Login struct {
			Username string `json:"username"`
		}
		var login Login
		if err := json.Unmarshal(loginBody, &login); err != nil {
			http.Error(w, `"Invalid JSON"`, http.StatusBadRequest)
			return
		}

		slog.Info("Here is the username passed for post", "value", login.Username)

		// everything past here assumes the passed json body is correct

		// 0-95, then add 33 then convert to its ascii representation
		len, errInt := rand.Int(rand.Reader, big.NewInt(10)) // Length of token should be between 10 and 20
		if errInt != nil {
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}
		len.Add(len, big.NewInt(10))

		token := createToken(int(len.Int64()))
		slog.Info("Created a new secure and random token for user", "username", login.Username, "token", token)
		jsonMessage, err := json.Marshal(map[string]string{"token": token})
		if err != nil {
			slog.Error("Errored while marshalling token for auth POST request", "error", err.Error())
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		if ok := a.usertokenmap.AddToken(login.Username, token); !ok {
			slog.Error("Could not store token with username")
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		w.Write(jsonMessage) // Implicitly writes statusOK to the header
	case http.MethodDelete:
		providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if a.usertokenmap.ContainsToken(providedtoken) {
			a.usertokenmap.RemoveToken(providedtoken)
			w.WriteHeader(http.StatusNoContent)
		} else {
			http.Error(w, `"Missing or invalid bearer token"`, http.StatusUnauthorized)
		}
	case http.MethodOptions:
		slog.Info("r.Method is OPTIONS in Auth")
	default:
		http.Error(w, `"Method not implemented"`, http.StatusForbidden)
	}
}

// createToken is a helper function which takes in the length of the token to be created
// and uses the crypto/rand package to randomly generate a secure token.
func createToken(length int) string {
	byteArray := make([]byte, length)
	_, err := rand.Read(byteArray)
	if err != nil {
		panic(err)
	}

	// Ensures that the returned token contains acceptable characters.
	return base64.RawStdEncoding.EncodeToString(byteArray)
}
