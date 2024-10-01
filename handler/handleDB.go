package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
)

func (router Router) handleDB(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	splitPath := strings.Split(r.URL.Path, "/")

	switch r.Method {
	case http.MethodPut:
		if router.odb.GetDatabase(splitPath[1]) != nil {
			msg := fmt.Sprintf(`"unable to create database %s: exists"`, splitPath[1])
			http.Error(w, msg, http.StatusBadRequest)
			return
		} else {
			// Create a new database and add it to OwlDB.
			db := router.dbfactory.CreateDatabase()
			router.odb.AddDatabase(splitPath[1], db)

			jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		var db databaseinterface.Database
		db = router.odb.GetDatabase(splitPath[1])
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
