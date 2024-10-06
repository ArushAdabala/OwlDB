package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
)

func (router Router) handleDB(w http.ResponseWriter, r *http.Request, prevPath string) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling database now")
	splitPath := strings.Split(r.URL.Path, "/")
	name := splitPath[1]                           // starts with slash so name is at index 1
	if len(splitPath) >= 3 && splitPath[2] != "" { // need to send off to appropriate place
		// r.URL.Path = r.URL.Path[len(name):] // maybe should keep the part right before actually
		if splitPath[len(splitPath)-1] == "" { // collection ends with slash; but this is incorrect anyways
			slog.Info("Sending to handle collection")
			router.handleColl(w, r, "")
			return
		} else {
			slog.Info("Sending to handle document")
			router.handleDoc(w, r, "")
			return
		}
	}
	slog.Info("Database is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		if router.odb.GetDatabase(name) != nil {
			http.Error(w, fmt.Sprintf(`"unable to create database %s: exists"`, name), http.StatusBadRequest)
			return
		} else {
			// Create a new database and add it to OwlDB.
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
