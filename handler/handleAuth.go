// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import (
	"bytes"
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
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/validator"
)

type Auth struct {
	usertokenmap usertokeninterface.TokenInterface
}

func (a Auth) handleAuth(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		// Handle OPTIONS requests. Allowable origins, methods, and handlers.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Allow", "POST, DELETE")
		w.Header().Set("Access-Control-Allow-Methods", "POST, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
	}

	// Header for all other requests
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	slog.Info("Headers have been set")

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
		validator, err := validator.NewJSONSchemaValidator("C:\\Users\\memak\\OneDrive\\Documents\\Rice\\comp318\\owldb-p1group50\\login.json")
		if err != nil {
			http.Error(w, "Failed to load schema", http.StatusBadRequest)
			return
		}
		slog.Info("This is the schema to validate against", "login schema", &validator)
		if err := jsonValue.Validate(validator.GetSchema()); err != nil {
			slog.Error("Errored while validating login body", "error", err.Error())
			http.Error(w, "JSON validation error", http.StatusBadRequest)
			return
		}

		// if loginBody == nil {
		// 	http.Error(w, `"content type must be application/json"`, http.StatusBadRequest)
		// 	return
		// }

		// if len(loginBody) == 0 {
		// 	http.Error(w, `"body is invalid JSON: unexpected end of JSON input"`, http.StatusBadRequest)
		// 	return
		// }

		loginBody = bytes.Trim(loginBody, "{}")
		key, val, found := bytes.Cut(loginBody, []byte(":"))
		if !found {
			http.Error(w, "can't parse JSON.  Raw result:\"unable to parse body: invalid character '\"' after object key\"", http.StatusBadRequest)
			return
		}

		// TO-DO: think this should be json visitor validated instead
		skey := string(key)
		slog.Info("Here is the string passed for post", "key", skey)
		// if skey != "username" {
		// 	http.Error(w, `"unable to parse body: missing username"`, http.StatusBadRequest)
		// 	return
		// }

		sval := string(val)
		slog.Info("Here is the username passed for post", "value", sval)
		// will be changed :)
		// if sval == "" {
		// 	slog.Info("good")
		// }

		// read from right after bracket until colon and make sure that is a string
		// if not error
		// if it is a string, read from colon to last bracket and make sure that is a string
		// if it is, generate a random token for that username which will last for 1 hour

		// everything past here assumes the passed json body is correct

		// 0-95, then add 33 then convert to its ascii representation
		// length 10-20
		len, errInt := rand.Int(rand.Reader, big.NewInt(10))
		if errInt != nil {
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		len.Add(len, big.NewInt(10))
		token := createToken(int(len.Int64()))
		slog.Info("Created a new secure and random token for user", "username", skey, "token", token)
		jsonMessage, err := json.Marshal(map[string]string{"token": token})
		if err != nil {
			slog.Error("Errored while marshalling token for auth POST request", "error", err.Error())
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		if ok := a.usertokenmap.AddToken(skey, token); !ok {
			slog.Error("Could not store token with username")
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		w.Write(jsonMessage)
		w.WriteHeader(http.StatusOK)
		// if token is generated using -t flag, it should last for 24 hours
	case http.MethodDelete:
		providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		if a.usertokenmap.ContainsToken(providedtoken) {
			a.usertokenmap.RemoveToken(providedtoken)
			w.WriteHeader(http.StatusNoContent)
		} else {
			http.Error(w, `"Missing or invalid bearer token"`, http.StatusUnauthorized)
		}
	default:
		http.Error(w, `"Method not implemented"`, http.StatusForbidden)
	}
}

func createToken(length int) string {
	byteArray := make([]byte, length)
	_, err := rand.Read(byteArray)
	if err != nil {
		panic(err)
	}

	return base64.StdEncoding.EncodeToString(byteArray)
}
