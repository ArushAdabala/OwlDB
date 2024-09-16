package requests

import (
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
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

func New() http.Handler {

	odb := OwlDB{
		OwlDB: make(map[string]*database.Database, 0),
	}

	db := database.Database{
		Documents: make(map[string]*document.Document, 0),
	}

	doc := document.Document{
		Collections: make(map[string]document.Collection, 0),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/{database}", odb.Add)
	mux.HandleFunc("GET /v1/{database}/", odb.Get)
	mux.HandleFunc("OPTIONS /v1/{database}", odb.Options)
	mux.HandleFunc("PUT /v1/{database}/{document}", doc.Add)
	mux.HandleFunc("GET /v1/{database}/{document}", doc.Get)
	mux.HandleFunc("OPTIONS /v1/{database}/{document}", doc.Options)

	return mux
}
