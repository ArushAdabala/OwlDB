package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
)

type CollectionHandler struct {
	coll collectioninterface.Collection
}

func NewCollectionHandler(coll collectioninterface.Collection) *CollectionHandler {
	return &CollectionHandler{coll: coll}
}

func (router Router) handleColl(w http.ResponseWriter, r *http.Request, prevPath string) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling collection now")
	splitPath := strings.Split(r.URL.Path, "/")
	name := splitPath[1]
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
