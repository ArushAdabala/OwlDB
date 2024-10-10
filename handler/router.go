package handler

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
)

const (
	DATABASE   = 0
	DOCUMENT   = 1
	COLLECTION = 2
)

// Holds the OwlDB instance factories to create database and document.
type Router struct {
	odb        odbInterface.OwlDB
	dbfactory  interfaces.DatabaseFactory
	docfactory interfaces.DocumentFactory
}

type Auth struct {
}

type ContextFullPath string

// Initializes a new Router with input factories and returns a HTTP handler.
func New(odbfactory odbInterface.OwlDBFactory, dbfactory interfaces.DatabaseFactory, docfactory interfaces.DocumentFactory) http.Handler {
	odb := odbfactory.CreateOwlDB()

	// Initialize Router with the OwlDB instance and factories.
	router := Router{
		odb:        odb,
		dbfactory:  dbfactory,
		docfactory: docfactory,
	}

	auth := &Auth{}

	// Create a ServeMux to handle HTTP requests.
	return odb.NewServeMux(router.route, auth.handleAuth)
}

// Handle HTTP requests based on method and path length.
func (router *Router) route(w http.ResponseWriter, r *http.Request) { // path at this point is the whole thing
	if r.Method == http.MethodOptions {
		// Handle OPTIONS requests. Allowable origins, methods, and handlers.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Allow", "GET, PUT")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
	}

	// Header for all other requests
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	slog.Info("Headers have been set")

	slog.Info("This path", "contains double slashes", strings.Contains(r.URL.Path, "//"))
	if strings.Contains(r.URL.Path, "//") && !strings.Contains(r.URL.Path, "///") { // handle double slashes in request
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Provided path contains double slashes")
		http.Error(w, "bad path: // not allowed", http.StatusBadRequest)
		return
	}

	// start with database handling
	// if path left is just a slash or empty (length 1 or 0), should handle request for database
	// else see if name of next section is a document or collection in db and pass to that one
	// if it is a name, but doesn't already exist, should create new based off ending slash
	// db := router.odb.GetDatabase(splitPath[2]) only need this line if each thing will have its own mux
	r = r.WithContext(context.WithValue(r.Context(), ContextFullPath("fullPath"), r.URL.Path))
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/v1")

	slog.Info("Going to send to handle database")
	splitPath := strings.Split(r.URL.Path, "/")
	dbname := splitPath[1]
	db := router.odb.GetDatabase(dbname)
	slog.Info("This database's existence: ", "dbname", dbname, "db exists", db != nil)
	if db == nil {
		slog.Info("Handling a nil database", "split path length", strconv.Itoa(len(splitPath)))
		if len(splitPath) >= 3 {
			if r.Method == http.MethodGet { // get request on nonexistent database
				http.Error(w, `"not found"`, http.StatusNotFound)
				return
			} else if splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // trying to do something with collection in a non-existent database
				http.Error(w, `"unable to create collection: not found"`, http.StatusNotFound)
				return
			} else if splitPath[len(splitPath)-1] != "" && r.Method == http.MethodPut {
				http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
				return
			}
		} else if len(splitPath) == 2 {
			db = router.dbfactory.CreateDatabase()
			slog.Info("Creating a nonexistent database", "db is not nil", db != nil)
		}
	}
	dbHandler := NewDatabaseHandler(router.odb, db, router.docfactory)
	slog.Info("Sending to handle database", "dbname", dbname, "db is not nil", db != nil)
	dbHandler.HandleDB(w, r) // if sending off, it is either a pre-existing db or handledb is stopping point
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

		if loginBody == nil {
			http.Error(w, `"content type must be application/json"`, http.StatusBadRequest)
			return
		}

		if len(loginBody) == 0 {
			http.Error(w, `"body is invalid JSON: unexpected end of JSON input"`, http.StatusBadRequest)
			return
		}

		loginBody = bytes.Trim(loginBody, "{}")
		key, val, found := bytes.Cut(loginBody, []byte(":"))
		if !found {
			http.Error(w, "can't parse JSON.  Raw result:\"unable to parse body: invalid character '\"' after object key\"", http.StatusBadRequest)
			return
		}

		// TO-DO: think this should be json visitor validated instead
		if string(key) != "username" {
			http.Error(w, `"unable to parse body: missing username"`, http.StatusBadRequest)
			return
		}

		// will be changed :)
		if string(val) == "" {
			slog.Info("good")
		}

		// read from right after bracket until colon and make sure that is a string
		// if not error
		// if it is a string, read from colon to last bracket and make sure that is a string
		// if it is, generate a random token for that username which will last for 1 hour

		// if token is generated using -t flag, it should last for 24 hours
	case http.MethodDelete:
	default:
		http.Error(w, `"Method not implemented"`, http.StatusForbidden)
	}
	panic("not implemented")
}
