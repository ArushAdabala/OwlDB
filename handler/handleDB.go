// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth. handleSSE is a special
// handler for dealing with subscriptions.
package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// A DatabaseHandler is a container of the current database being operated on, the overarching
// owldb structure, and a document factory for creating a new document as needed.
// DatabaseHandler should only be instantiated inside of route, and then HandleDB will
// operate on the DatabaseHandler.
type DatabaseHandler struct {
	owldb              odbInterface.OwlDB
	db                 containers.DocumentContainer
	body               []byte
	colFactory         containers.CollectionFactory
	docFactory         containers.DocumentFactory
	eventmanager       EventManager
	username           string
	docslfactory       skiplistInterface.SkipListFactory[string, containers.Document]
	containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer]
	schemaPath         string
}

// NewDatabaseHandler creates a pointer to a new DatabaseHandler with all of its fields initialized
// and returns that DatabaseHandler to the caller. None of the parameters passed should be nil.
func NewDatabaseHandler(docslfactory skiplistInterface.SkipListFactory[string, containers.Document], containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer], owldb odbInterface.OwlDB, db containers.DocumentContainer, body []byte, colFact containers.CollectionFactory, docFact containers.DocumentFactory, em EventManager, username string, schemaPath string) *DatabaseHandler {
	return &DatabaseHandler{owldb: owldb, db: db, body: body, docFactory: docFact, eventmanager: em, username: username, colFactory: colFact, docslfactory: docslfactory, containerslfactory: containerslfactory, schemaPath: schemaPath}
}

// handleDB is a handler function which handles requests on databases, or passes on responsibility
// to the document that follows the database in the path. The url path should be of the structure
// /{dbname}/... where the database is the first item in the path after a leading slash.
func (dbhandler *DatabaseHandler) handleDB(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error

	slog.Info("Handling database now")

	splitPath := strings.Split(r.URL.Path, "/")
	dbname := splitPath[1]                                                         // starts with slash so name is at index 1
	if len(splitPath) > 2 && (splitPath[2] != "" || r.Method == http.MethodPost) { // database must be followed by document
		docname := splitPath[2]
		doc := dbhandler.db.GetDocObject(docname)
		slog.Info("Checking if document is nil in handleDB", "docname", docname, "doc is nil", doc == nil, "split path length", strconv.Itoa(len(splitPath)))
		if doc == nil { // If this is true, it is either a PUT/POST on a document or an error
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
			} else if len(splitPath) > 3 {
				if len(splitPath)%2 == 1 && ((splitPath[len(splitPath)-1] == "" && r.Method == http.MethodGet) || r.Method == http.MethodPatch) { // wants to get nested doc or docs
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, fmt.Sprintf("unable to retrieve document %s: not found", docname), http.StatusNotFound)
					return
				} else if (len(splitPath)%2 == 1 && splitPath[len(splitPath)-1] != "") || (len(splitPath)%2 == 0 && splitPath[len(splitPath)-1] == "") && r.Method == http.MethodGet {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "bad resource path", http.StatusBadRequest)
					return
				} else if len(splitPath)%2 == 0 && r.Method == http.MethodPatch {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "bad resource path", http.StatusBadRequest)
					return
				} else if splitPath[3] != "" && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // trying to create a collection on nonexistent document
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, fmt.Sprintf("unable to create collection: unable to retrieve document %s: not found", docname), http.StatusNotFound)
					return
				} else if len(splitPath)%2 == 1 && r.Method == http.MethodPost {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "unable to create document: not found", http.StatusNotFound)
					return
				} else if len(splitPath)%2 == 0 && r.Method == http.MethodPost {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "unable to create document: bad resource path", http.StatusBadRequest)
					return
				} else if r.Method == http.MethodPatch && splitPath[len(splitPath)-1] == "" {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "cannot PATCH collections", http.StatusBadRequest)
					return
				} else {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					slog.Error("unhandled error in handleDB")
					http.Error(w, `"Malformed request"`, http.StatusForbidden)
					return
				}
			} else if len(splitPath) == 3 && r.Method == http.MethodGet {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to retrieve document %s: not found", docname), http.StatusNotFound)
				return
			} else if len(splitPath) == 3 && r.Method == http.MethodPatch {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "not found", http.StatusNotFound)
				return
			} else {
				// Handle creating a new document.
				// Read the request body.
				slog.Info("Need to handle creating a new document")
				body := dbhandler.body
				slog.Info("This is the document body in handleDB", "docbody", body, "body length", len(body))

				if body == nil {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "content type must be application/json", http.StatusBadRequest)
					return
				}

				if len(body) == 0 {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "body is invalid JSON: unexpected end of JSON input", http.StatusBadRequest)
					return
				}
				// strip single quotes from body
				strippedBody := bytes.Trim(body, "'")
				fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
				fullPath = strings.TrimPrefix(fullPath, "/v1/")
				returnPath := fullPath[strings.Index(fullPath, "/"):]
				doc = dbhandler.docFactory.CreateDocument(strippedBody, returnPath, fullPath, dbhandler.username, dbhandler.containerslfactory)
				slog.Info("Creating a nonexistent document", "docname", docname, "doc body", strippedBody)
			}
		} else if r.Method == http.MethodPut && splitPath[len(splitPath)-1] == docname {
			slog.Info("Overwriting document on put in handleDB")
			doc = dbhandler.docFactory.CreateDocument(bytes.Trim(dbhandler.body, "'"), doc.GetReturnPath(), doc.GetFullPath(), dbhandler.username, dbhandler.containerslfactory)
		}
		dochandler := NewDocumentHandler(dbhandler.docslfactory, dbhandler.containerslfactory, dbhandler.db, doc, dbhandler.colFactory, dbhandler.docFactory, dbhandler.body, dbhandler.eventmanager, dbhandler.username, dbhandler.schemaPath)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+dbname)
		slog.Info("Sending to handle document", "docname", docname, "doc is not nil", doc != nil)
		dochandler.handleDoc(w, r)
		return
	}

	slog.Info("Database is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in database put")
		if dbhandler.owldb.GetDatabase(dbname) != nil {
			writeError(w, fmt.Sprintf("unable to create database %s: exists", dbname), http.StatusBadRequest)
			return
		} else {
			// Add the created database to OwlDB.
			ok := dbhandler.owldb.AddDatabase(dbname, dbhandler.db)
			if !ok {
				slog.Error("Did not properly add database to owldb", "dbname", dbname, "db is nil", dbhandler.db == nil)
				return
			}

			jsonMessage, err = json.Marshal(map[string]string{"uri": r.Context().Value(ContextFullPath("fullPath")).(string)})
			if err != nil {
				slog.Error("Errored while marshalling path for database PUT request", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in database get")
		slog.Info("A get request has been made on this database", "dbname", dbname)
		var db containers.DocumentContainer
		db = dbhandler.owldb.GetDatabase(dbname)
		if db == nil {
			writeError(w, "not found", http.StatusNotFound)
			return
		} else {
			// Check for intervals for range query
			queryParams := r.URL.Query()
			interval := queryParams.Get("interval")
			var low, high string

			if interval != "" {
				trimmedInterval := strings.Trim(interval, "[]")
				bounds := strings.Split(trimmedInterval, ",")
				if len(bounds) > 0 {
					low = bounds[0]
				}
				if len(bounds) > 1 {
					high = bounds[1]
				}
			}

			allDocs := db.GetAllDocuments(w)
			filteredDocs := make([]containers.DocContent, 0)

			for _, doc := range allDocs {
				docName := doc.GetContentPath()[strings.LastIndex(doc.GetContentPath(), "/")+1:]
				if (low == "" || docName >= low) && (high == "" || docName <= high) {
					filteredDocs = append(filteredDocs, doc)
				}
			}

			jsonMessage, err = json.Marshal(filteredDocs) //Get all documents from the database.
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				slog.Error("Errored while marshalling all document's on a database GET request", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			// Check for subscription request
			mode := queryParams.Get("mode")
			if mode == "subscribe" {
				providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				dbhandler.eventmanager.ServeHTTP(w, r, dbhandler.db.GetFullPath(), providedtoken, dbhandler.db)
			} else {
				w.Header().Set("Content-Type", "application/json")
			}

			status = http.StatusOK

			//

			// jsonMessage, err = json.Marshal(db.GetAllDocuments(w)) // Get all documents from the database.
			// if err != nil {
			// 	slog.Error("Errored while marshalling the results of get all documents", "error", err.Error())
			// 	http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			// 	return
			// }
			// status = http.StatusOK
		}
	case http.MethodDelete:
		//w.Header().Set("Access-Control-Allow-Origin", "*")
		//w.Header().Set("Content-Type", "application/json")
		slog.Info("No headers have been set in database delete")
		if dbhandler.owldb.GetDatabase(dbname) == nil {
			writeError(w, "not found", http.StatusNotFound)
			return
		} else {
			dbhandler.owldb.DeleteDatabase(dbname)
			status = http.StatusNoContent
		}
	default:
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)
}
