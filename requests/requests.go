package https

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

type Requester interface {
	Add(w http.ResponseWriter, r *http.Request)
	Get(w http.ResponseWriter, r *http.Request)
	Options(w http.ResponseWriter, r *http.Request)
}

type OwlDB struct {
	mu    sync.Mutex
	owlDB map[string]*database.Database
}

// OH: TA Nat says it's okay and is a good implementation
// OH: if so, should it be one handler like this that has separate cases for doc put and db put, etc?
// OH: or one handler with the same case for each and then the respective functions split it out to db or doc, etc?
// OH: or a handler for db, doc, and collection based off the paths here
func (odb *OwlDB) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Group: Here we could have if statements to determine if the put is for database or document
	// See put commented code
	// I am leaning towards this method personally, so we can just send directly to the correct package
	// Or we could have separate cases for put database and get database, etc.
	// would have to change switch variable as well for that though so I won't give an example
	switch r.Method {
	case "PUT":
		// if r.URL.Path[len(r.URL.Path)] == '/' {
		// 	// database; also could be collection, should add condition that length of split path is > than 3
		// 	odb.Add(w, r)
		// } else {
		// 	// document

		// }
		odb.Add(w, r)
	case "GET":
		odb.Get(w, r)
	case "OPTIONS": // this is the same for database and document
		odb.Options(w, r)
	}
}

// OH: for these functions, does it make sense to send most of the logic out to the respective package with a clearer header?
// OH: this method helps with not having to publicize mutexes which is TERRIBLE DESIGN
// Group: In the functions here, we can have it point to database or document as needed
func (odb *OwlDB) Add(w http.ResponseWriter, r *http.Request) {
	//add docstring
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		slog.Error("addDatabase: invalid path", "path", path)
		http.Error(w, `"invalid Database Name"`, http.StatusBadRequest)
		return
	}

	name := path[2]

	odb.mu.Lock()
	defer odb.mu.Unlock()

	slog.Info("createDatabase", "name", name)

	db := database.New()

	if _, ok := odb.owlDB[name]; !ok {
		odb.owlDB[name] = db
		// Return path to the client
		jsonPath, err := json.Marshal(map[string]string{"uri": r.URL.Path})
		if err != nil {
			// This should never happen
			slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Write(jsonPath)
	} else {
		uncoded := fmt.Sprintf("unable to create database %s: exists", name)
		errString, err := json.Marshal(uncoded)
		if err != nil {
			// This should never happen
			slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		w.Write(errString)
	}
}

func (odb *OwlDB) Get(w http.ResponseWriter, r *http.Request) {
	odb.mu.Lock()
	defer odb.mu.Unlock()

	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 4 {
		slog.Error("addDatabase: invalid path", "path", path)
		http.Error(w, `"invalid Database Name"`, http.StatusBadRequest)
		return
	}

	name := path[2]

	odb.owlDB[name].mu.Lock()
	defer odb.owlDB[name].mu.Unlock()

	slog.Info("getDatabase", "name", name)

	docList := make([]map[string]any, 0)
	for docName, document := range odb.owlDB[name].documents {
		currDoc := make(map[string]any)
		currDoc["path"] = "/" + docName

		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(odb.owlDB[name].documents[docName].Content, &jsonVal)
		if err != nil {
			http.Error(w, "unable to read content", http.StatusBadRequest)
		}

		currDoc["doc"] = jsonVal
		currDoc["meta"] = document.Metadata
		docList = append(docList, currDoc)
	}
	jsonDoc, err := json.Marshal(docList)

	if err != nil {
		// This should never happen
		slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonDoc)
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
		owlDB: make(map[string]*database.Database, 0),
	}

	// db := database.Database{
	// 	Documents: make(map[string]*document.Document, 0),
	// }

	// doc := document.Document{
	// 	Collections: make(map[string]document.Collection, 0),
	// }

	mux := http.NewServeMux()
	mux.Handle("/v1/", odb)
	// the below altered line could also work and do the switch statements on http
	// mux.HandleFunc("/v1/", odb.Add)
	// mux.HandleFunc("GET /v1/{database}/", odb.Get)
	// mux.HandleFunc("OPTIONS /v1/{database}", odb.Options)
	// mux.HandleFunc("PUT /v1/{database}/{document}", doc.Add)
	// mux.HandleFunc("GET /v1/{database}/{document}", doc.Get)
	// mux.HandleFunc("OPTIONS /v1/{database}/{document}", doc.Options)

	return mux
}
