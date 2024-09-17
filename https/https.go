package https

import (
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
)

type Requester interface {
	Add(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	Options(w http.ResponseWriter, r *http.Request)
}

type OwlDB struct {
	Mu    sync.Mutex
	OwlDB map[string]*database.Database
}

func (odb *OwlDB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case "PUT":
		odb.Add(w, r)
	case "GET":
		odb.Get(w, r)
	case "OPTIONS":
		odb.Options(w, r)
	}
}

func (odb *OwlDB) Add(w http.ResponseWriter, r *http.Request) {
	odb.Mu.Lock()
	defer odb.Mu.Unlock()
}

func (odb *OwlDB) Get(w http.ResponseWriter, r *http.Request) {
	odb.Mu.Lock()
	defer odb.Mu.Unlock()
}

func (odb *OwlDB) Options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Allow", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

func New() http.Handler {

	odb := &OwlDB{
		OwlDB: make(map[string]*database.Database, 0),
	}

	// db := database.Database{
	// 	Documents: make(map[string]*document.Document, 0),
	// }

	// doc := document.Document{
	// 	Collections: make(map[string]document.Collection, 0),
	// }

	mux := http.NewServeMux()
	mux.Handle("/v1/", odb)
	// mux.HandleFunc("PUT /v1/{database}", odb.Add)
	// mux.HandleFunc("GET /v1/{database}/", odb.Get)
	// mux.HandleFunc("OPTIONS /v1/{database}", odb.Options)
	// mux.HandleFunc("PUT /v1/{database}/{document}", doc.Add)
	// mux.HandleFunc("GET /v1/{database}/{document}", doc.Get)
	// mux.HandleFunc("OPTIONS /v1/{database}/{document}", doc.Options)

	return mux
}
