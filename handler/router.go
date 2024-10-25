// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth. handleSSE is a special
// handler for dealing with subscriptions.
package handler

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertokeninterface"
)

// Holds the OwlDB instance factories to create database and document.
type Router struct {
	odb                odbInterface.OwlDB
	dbfactory          containers.DatabaseFactory
	docfactory         containers.DocumentFactory
	colfactory         containers.CollectionFactory
	usertokenmap       usertokeninterface.TokenInterface
	eventmanager       EventManager
	tslfactory         skiplistInterface.SkipListFactory[string, string]
	docslfactory       skiplistInterface.SkipListFactory[string, containers.Document]
	containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer]
	schemapath         string
}

// A ContextFullPath is a named type for accessing the full request URL path for PUT response bodies.
type ContextFullPath string

// Initializes a new Router with input factories and returns a HTTP handler.
func New(tslfactory skiplistInterface.SkipListFactory[string, string], docslfactory skiplistInterface.SkipListFactory[string, containers.Document], containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer], odbfactory odbInterface.OwlDBFactory, colfactory containers.CollectionFactory, dbfactory containers.DatabaseFactory, docfactory containers.DocumentFactory, utm usertokeninterface.TokenInterface, em EventManager, schemapath string) http.Handler {
	odb := odbfactory.CreateOwlDB(containerslfactory)

	// Initialize Router with the OwlDB instance and factories.
	router := Router{
		odb:                odb,
		dbfactory:          dbfactory,
		docfactory:         docfactory,
		colfactory:         colfactory,
		usertokenmap:       utm,
		eventmanager:       em,
		tslfactory:         tslfactory,
		docslfactory:       docslfactory,
		containerslfactory: containerslfactory,
		schemapath:         schemapath,
	}

	auth := &Auth{
		usertokenmap: utm,
	}

	// Create a ServeMux to handle HTTP requests.
	return odb.NewServeMux(router.route, auth.handleAuth)
}

// route handles HTTP requests based on method and path length.
func (router *Router) route(w http.ResponseWriter, r *http.Request) { // path at this point is the whole thing
	if r.Method == http.MethodOptions {
		// Handle OPTIONS requests. Allowable origins, methods, and handlers.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Allow", "GET, PUT, POST, DELETE, PATCH")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT, POST, DELETE, PATCH")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		w.WriteHeader(http.StatusOK)
	}
	slog.Info("current method", "r.method", r.Method)
	// Header for all other requests

	slog.Info("This path", "contains double slashes", strings.Contains(r.URL.Path, "//"))
	if strings.Contains(r.URL.Path, "//") && !strings.Contains(r.URL.Path, "///") { // handle double slashes in request
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Provided path contains double slashes")
		writeError(w, "bad path: // not allowed", http.StatusBadRequest)
		return
	}

	// Check that provided user has a token in the system
	providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	slog.Info("This is the header associated with authorization", "auth header", r.Header.Get("Authorization"))
	slog.Info("This is the provided token", "their token", providedtoken)
	if !router.usertokenmap.ContainsToken(providedtoken) && r.Method == http.MethodOptions {
		return
	} else if !router.usertokenmap.ContainsToken(providedtoken) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		writeError(w, "unauthorized", http.StatusUnauthorized)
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

	r = r.WithContext(context.WithValue(r.Context(), ContextFullPath("fullPath"), r.URL.Path))
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/v1")

	slog.Info("Going to send to handle database")
	splitPath := strings.Split(r.URL.Path, "/")
	dbname := splitPath[1]
	db := router.odb.GetDatabase(dbname)
	slog.Info("This database's existence: ", "dbname", dbname, "db exists", db != nil)
	if db == nil {
		slog.Info("Handling a nil database", "split path length", strconv.Itoa(len(splitPath)))
		if r.Method == http.MethodDelete {
			if len(splitPath)%2 == 1 {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "not found", http.StatusNotFound)
				return
			} else {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "bad resource path", http.StatusNotFound)
				return
			}
		} else if len(splitPath) >= 3 {
			if r.Method == http.MethodGet && ((len(splitPath)%2 == 1 && splitPath[len(splitPath)-1] != "") || (len(splitPath)%2 == 0 && splitPath[len(splitPath)-1] == "")) { // get request on nonexistent database
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "bad resource path", http.StatusBadRequest)
				return
			} else if r.Method == http.MethodPatch && splitPath[len(splitPath)-1] == "" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "cannot PATCH collections", http.StatusBadRequest)
				return
			} else if r.Method == http.MethodGet || r.Method == http.MethodPatch {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "not found", http.StatusNotFound)
				return
			} else if splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // trying to do something with collection in a non-existent database
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "unable to create collection: bad resource path", http.StatusBadRequest)
				return
			} else if splitPath[len(splitPath)-1] != "" && r.Method == http.MethodPut {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "containing collection/document does not exist", http.StatusNotFound)
				return
			} else if r.Method == http.MethodPost && len(splitPath)%2 == 0 && splitPath[len(splitPath)-1] == "" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "unable to create document: bad resource path", http.StatusBadRequest)
				return
			} else if r.Method == http.MethodPost && len(splitPath)%2 == 1 {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "unable to create document: not found", http.StatusNotFound)
				return
			} else {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				slog.Error("unhandled error in router")
				http.Error(w, `"Malformed request"`, http.StatusForbidden)
				return
			}
		} else if len(splitPath) == 2 {
			fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
			fullPath = strings.TrimPrefix(fullPath, "/v1/")
			db = router.dbfactory.CreateDatabase(fullPath+"/", router.docslfactory)
			slog.Info("Creating a nonexistent database", "db is not nil", db != nil)
		} else {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Content-Type", "application/json")
			slog.Error("unhandled error in router")
			http.Error(w, `"Malformed request"`, http.StatusForbidden)
			return
		}
	}
	dbHandler := NewDatabaseHandler(router.docslfactory, router.containerslfactory, router.odb, db, body, router.colfactory, router.docfactory, router.eventmanager, router.usertokenmap.GetUsername(providedtoken), router.schemapath)
	slog.Info("Sending to handle database", "dbname", dbname, "db is not nil", db != nil)
	dbHandler.handleDB(w, r) // if sending off, it is either a pre-existing db or handledb is stopping point
}

// writeError writes the appropriate error status, and
func writeError(w http.ResponseWriter, msg string, status int) {
	marshalled, err := json.Marshal(msg)
	if err != nil {
		slog.Error("Errored while marshalling error message")
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
	}

	w.WriteHeader(status)
	w.Write(marshalled)
}
