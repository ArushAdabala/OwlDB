// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/sseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertokeninterface"
)

// Holds the OwlDB instance factories to create database and document.
type Router struct {
	odb          odbInterface.OwlDB
	dbfactory    interfaces.DatabaseFactory
	docfactory   interfaces.DocumentFactory
	usertokenmap usertokeninterface.TokenInterface
	eventmanager sseinterface.EventManager
	schemapath   string
}

// A ContextFullPath is a named type for accessing the full request URL path for PUT response bodies.
type ContextFullPath string

// Initializes a new Router with input factories and returns a HTTP handler.
func New(odbfactory odbInterface.OwlDBFactory, dbfactory interfaces.DatabaseFactory, docfactory interfaces.DocumentFactory, utm usertokeninterface.TokenInterface, em sseinterface.EventManager, schemapath string) http.Handler {
	odb := odbfactory.CreateOwlDB()

	// Initialize Router with the OwlDB instance and factories.
	router := Router{
		odb:          odb,
		dbfactory:    dbfactory,
		docfactory:   docfactory,
		usertokenmap: utm,
		eventmanager: em,
		schemapath:   schemapath,
	}

	auth := &Auth{
		usertokenmap: utm,
	}

	// Create a ServeMux to handle HTTP requests.
	return odb.NewServeMux(router.route, auth.handleAuth)
}

// Handle HTTP requests based on method and path length.
func (router *Router) route(w http.ResponseWriter, r *http.Request) { // path at this point is the whole thing
	//slog.Info("This is the request header at the very start", "req header", r.Header)
	if r.Method == http.MethodOptions {
		// Handle OPTIONS requests. Allowable origins, methods, and handlers.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Allow", "GET, PUT, POST, DELETE")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.WriteHeader(http.StatusOK)
	}
	//slog.Info("Request header after options", "new req header", r.Header)
	slog.Info("current method", "r.method", r.Method)
	// Header for all other requests

	slog.Info("This path", "contains double slashes", strings.Contains(r.URL.Path, "//"))
	if strings.Contains(r.URL.Path, "//") && !strings.Contains(r.URL.Path, "///") { // handle double slashes in request
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Provided path contains double slashes")
		http.Error(w, "bad path: // not allowed", http.StatusBadRequest)
		return
	}

	// Check that provided user has a token in the system
	providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	//slog.Info("This is the header", "all header", r.Header)
	slog.Info("This is the header associated with authorization", "auth header", r.Header.Get("Authorization"))
	slog.Info("This is the provided token", "their token", providedtoken)
	if !router.usertokenmap.ContainsToken(providedtoken) && r.Method == http.MethodOptions {
		return
	} else if !router.usertokenmap.ContainsToken(providedtoken) {
		http.Error(w, `"unauthorized"`, http.StatusUnauthorized)
		return
	}

	slog.Info("This user has a valid token", "their token", providedtoken)
	// If it is a document PUT (or PATCH?) request, check the body of the request first
	firstSplitPath := strings.Split(r.URL.Path, "/")
	slog.Info("Split path before any trims is", "split path", firstSplitPath)
	var body []byte
	var ok bool
	if ((!strings.HasSuffix(r.URL.Path, "/") && r.Method == http.MethodPut) || r.Method == http.MethodPost) && len(firstSplitPath) > 3 {
		slog.Info("Sending to check the document body")
		if body, ok = docBodyCheck(w, r.Body, router.schemapath); !ok {
			return
		}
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
			fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
			fullPath = strings.TrimPrefix(fullPath, "/v1/")
			db = router.dbfactory.CreateDatabase(fullPath + "/")
			slog.Info("Creating a nonexistent database", "db is not nil", db != nil)
		}
	}
	dbHandler := NewDatabaseHandler(router.odb, db, body, router.docfactory, router.eventmanager)
	slog.Info("Sending to handle database", "dbname", dbname, "db is not nil", db != nil)
	dbHandler.HandleDB(w, r) // if sending off, it is either a pre-existing db or handledb is stopping point
}
