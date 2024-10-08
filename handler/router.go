package handler

import (
	"context"
	"log/slog"
	"net/http"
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
	// mux := http.NewServeMux()
	// mux.HandleFunc("/v1/", router.route)
	// mux.HandleFunc("/auth", router.handleAuth)

	// dbmux := http.NewServeMux()
	// dbmux.HandleFunc("/{database}", router.handleDB)
	// mux.Handle("/v1/", http.StripPrefix("/v1", dbmux))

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
	//var jsonMessage []byte // JSON data response.
	//var status int         // HTTP status code.
	//var err error

	// Not working again, no response from server as though it's not even processing it as a path to send anywhere
	// Actually, this is working on swagger which is weird but okay!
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
		if len(splitPath) >= 3 && splitPath[2] != "" { // trying to do something with docs/collections in a non-existent database
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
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
	panic("not implemented")
}

// func (router *Router) createDBForPut(next *http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		if r.Method == http.MethodPut {
// 			splitPath := strings.Split(r.URL.Path, "/")
// 			dbname := splitPath[1]
// 			db := router.odb.GetDatabase(dbname)
// 			if db == nil && len(splitPath) == 3 && splitPath[2] == "" {
// 				db = router.dbfactory.CreateDatabase()
// 				router.odb.AddDatabase(dbname, db)

// 				jsonMessage, err := json.Marshal(map[string]string{"uri": r.Context().Value("fullPath").(string)})
// 				if err != nil {
// 					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
// 					return
// 				}

// 				w.WriteHeader(http.StatusCreated)
// 				w.Write(jsonMessage)
// 			}
// 		}
// 	})
// }
