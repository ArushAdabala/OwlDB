package handler

import (
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/parsing"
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

type DocMux struct {
	docmux *http.ServeMux
}

type CollMux struct {
	collmux *http.ServeMux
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

	// Create a ServeMux to handle HTTP requests.
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/", router.route)
	mux.HandleFunc("/auth", router.handleAuth)

	dbmux := http.NewServeMux()
	dbmux.HandleFunc("/{database}", router.handleDB)
	mux.Handle("/v1/", http.StripPrefix("/v1", dbmux))

	return mux
}

// Handle HTTP requests based on method and path length.
func (router Router) route(w http.ResponseWriter, r *http.Request) {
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

	var jsonMessage []byte // JSON data response.
	var status int         // HTTP status code.
	//var err error

	splitPath := strings.Split(r.URL.Path, "/")
	parseInfo := parsing.ParseRequest(r.URL.Path, splitPath, r.Method)
	if parseInfo.Errored {
		http.Error(w, parseInfo.ErrString, parseInfo.Status)
		return
	}

	if parseInfo.Datatype == DATABASE {
		// dbmux := http.NewServeMux()
		// dbmux.HandleFunc("/{database}", router.handleDB)

		router.handleDB(w, r)
	} else if parseInfo.Datatype == DOCUMENT {
		router.handleDoc(w, r)
	} else { // datatype is a collection
		router.handleColl(w, r)
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)

}

func (router Router) handleAuth(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

func (router Router) handleColl(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}
