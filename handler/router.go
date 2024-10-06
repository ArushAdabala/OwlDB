package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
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
	dbfactory  databaseinterface.DatabaseFactory
	docfactory documentinterface.DocumentFactory
}

type Auth struct {
}

// Initializes a new Router with input factories and returns a HTTP handler.
func New(odbfactory odbInterface.OwlDBFactory, dbfactory databaseinterface.DatabaseFactory, docfactory documentinterface.DocumentFactory) http.Handler {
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
	r.URL.Path = strings.TrimPrefix(r.URL.Path, "/v1")
	slog.Info("Sent to handle database")
	router.handleDB(w, r, "/v1")
}

func (a Auth) handleAuth(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

func (router Router) handleColl(w http.ResponseWriter, r *http.Request, prevPath string) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling collection now")
	splitPath := strings.Split(r.URL.Path, "/")
	cntname := splitPath[1]
	name := splitPath[2]
	if len(splitPath) > 3 && splitPath[3] != "" {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+cntname) // should start with slash
		slog.Info("Sending to handle document")
		router.handleDoc(w, r, prevPath+"/"+cntname)
		return
	}
	slog.Info("Collection is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		if router.odb.GetDatabase(cntname) != nil { // TO-DO: need to get the collection from the appropriate document actually
			http.Error(w, fmt.Sprintf(`"unable to create collection %s: exists"`, name), http.StatusBadRequest)
			return
		} else {
			// TO-DO: Create a new collection and add it to appropriate document.
			db := router.dbfactory.CreateDatabase()
			//db.NewServeMux(name, router.handleDB)
			router.odb.AddDatabase(name, db)

			jsonMessage, err = json.Marshal(map[string]string{"uri": prevPath + r.URL.Path})
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		var db databaseinterface.Database
		db = router.odb.GetDatabase(name)
		if db == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			jsonMessage, err = json.Marshal(db.GetAllDocuments(w)) //Get all documents from the database.
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			status = http.StatusOK
		}
	case http.MethodPost:
	case http.MethodDelete:
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

func (router Router) SetDocMux() {
	// odbmux.Handle("/{database}/", http.StripPrefix("/{database}", docmux))
}

func (router Router) SetCollMux() {
	// docmux.Handle("/{document}", http.StripPrefix("/{document}", collmux))
}
