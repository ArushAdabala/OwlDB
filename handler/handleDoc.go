// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"math/big"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/validator"
)

// A DocumentHandler is a container of the current document being operated on, the structure
// containing it, and a collection factory for creating a new collection as needed.
// DocumentHandler should only be instantiated inside of HandleColl or HandleDB, and then HandleDoc will
// operate on the DocumentHandler.
type DocumentHandler struct {
	container   interfaces.DocumentContainer
	doc         interfaces.Document
	body        []byte
	collFactory interfaces.CollectionFactory
}

// NewDocumentHandler creates a pointer to a new DocumentHandler with all of its fields initialized
// and returns that DocumentHandler to the caller. None of the parameters passed should be nil.
func NewDocumentHandler(container interfaces.DocumentContainer, doc interfaces.Document, collFact interfaces.CollectionFactory, body []byte) *DocumentHandler {
	return &DocumentHandler{container: container, doc: doc, collFactory: collFact, body: body}
}

// HandleDoc is a handler function which handles requests on documents, or passes on responsibility
// to the collection that follows the document in the path. The url path should be of the structure
// /{docname}/... where the document is the first item in the path after a leading slash.
func (dochandler *DocumentHandler) HandleDoc(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling document now")
	splitPath := strings.Split(r.URL.Path, "/")
	docname := splitPath[1]
	if len(splitPath) > 3 && splitPath[2] != "" { // collection following document in path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+docname) // should start with slash
		collname := splitPath[2]
		coll := dochandler.doc.GetCollection(collname)
		if coll == nil {
			if len(splitPath) >= 4 && r.Method == http.MethodGet { // get request on a collection or document
				http.Error(w, fmt.Sprintf(`"unable to retrieve collection %s: not found"`, collname), http.StatusNotFound)
				return
			} else if len(splitPath) >= 4 && splitPath[len(splitPath)-1] != "" && r.Method == http.MethodPut {
				http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
				return
			} else if len(splitPath) > 4 && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut {
				http.Error(w, fmt.Sprintf(`"unable to create collection: unable to retrieve collection %s: not found"`, collname), http.StatusNotFound)
				return
			} else if len(splitPath) == 4 && splitPath[3] == "" {
				coll = dochandler.collFactory.CreateCollection()
				slog.Info("Creating a nonexistent collection", "collname", collname, "coll is still nil", coll == nil)
			}
		}
		collhandler := NewCollectionHandler(dochandler.doc, coll, dochandler.body, document.NewFactory())
		slog.Info("Sending to handle collection", "collname", collname, "coll is not nil", coll != nil)
		collhandler.HandleColl(w, r) // document will only be followed by collection
		return
	}

	slog.Info("Document is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		// Handle creating a new document.
		// Get the database, create a new document, and add the document to the database.
		container := dochandler.container
		if container == nil {
			http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
			return
		} else {
			existed := false
			if container.GetDocument(w, docname) != nil {
				existed = true
			}
			doc := dochandler.doc
			//doc.NewServeMux(docname, router.handleDoc)
			ok := container.AddDocument(docname, doc)
			if !ok {
				slog.Error("Did not properly add document", "docname", docname, "doc is not nil", doc != nil)
			}

			// Marshal the document's path.
			jsonMessage, err = json.Marshal(map[string]string{"uri": r.Context().Value(ContextFullPath("fullPath")).(string)})
			if err != nil {
				slog.Error("Errored while marshalling document's path", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			if existed {
				status = http.StatusOK
			} else {
				status = http.StatusCreated
			}
		}
	case http.MethodGet:
		var container interfaces.DocumentContainer
		container = dochandler.container
		if container == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			document := container.GetDocument(w, docname)
			if document == nil {
				msg := fmt.Sprintf(`"unable to retrieve document %s: not found"`, docname)
				http.Error(w, msg, http.StatusNotFound)
				return
			} else {
				jsonMessage, err = json.Marshal(document)
				if err != nil {
					slog.Error("Errored while marshalling document in document GET request", "error", err.Error())
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}
				status = http.StatusOK
			}
		}
	case http.MethodPost:
		// Handle creating a new document.
		// Get the database, create a new document, and add the document to the database.
		container := dochandler.container
		if container == nil {
			http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
			return
		} else {
			// Ensures that the returned token contains acceptable characters.
			randName, err := genRandName()
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			for {
				if container.GetDocument(w, randName) != nil {
					randName, err = genRandName()
					if err != nil {
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}
				} else {
					break
				}
			}

			doc := dochandler.doc

			//doc.NewServeMux(docname, router.handleDoc)
			ok := container.AddDocument(randName, doc)
			if !ok {
				slog.Error("Did not properly add document", "docname", docname, "doc is not nil", doc != nil)
			}

			returnPath := r.Context().Value(ContextFullPath("fullPath")).(string)
			returnPath += randName
			// Marshal the document's path.
			jsonMessage, err = json.Marshal(map[string]string{"uri": returnPath})
			if err != nil {
				slog.Error("Errored while marshalling document's path", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodDelete:
		container := dochandler.container
		if container == nil {
			http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
			return
		} else {
			if container.GetDocument(w, docname) == nil {
				http.Error(w, `"Document does not exist"`, http.StatusNotFound)
				return
			}

			container.DeleteDocument(docname)
			status = http.StatusOK
		}
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

// docBodyCheck is a helper function which handles the validating of a document body
// if the current request is a PUT or PATCH on a document. The schemaPath must be
// a non-empty string, and this function will return the body if it matches the schema.
func docBodyCheck(w http.ResponseWriter, rBody io.ReadCloser, schemaPath string) ([]byte, bool) {
	body, err := io.ReadAll(rBody)
	if err != nil {
		http.Error(w, `"unable to read body"`, http.StatusBadRequest)
		return nil, false
	}

	// JSON Schema validation.
	slog.Info("Here is the schema path", "schemaPath", schemaPath)

	var jsonValue jsondata.JSONValue
	if err := json.Unmarshal(body, &jsonValue); err != nil {
		http.Error(w, `"Invalid JSON"`, http.StatusBadRequest)
		return nil, false
	}

	slog.Info("This is the jsonvalue to be validated", "doc body", jsonValue)
	validator, err := validator.NewJSONSchemaValidator(schemaPath)
	if err != nil {
		http.Error(w, `"Failed to load schema"`, http.StatusBadRequest)
		return nil, false
	}

	slog.Info("This is the schema being validated against", "schema", &validator)
	// This does not give us the required error messages :/
	if err := jsonValue.Validate(validator.GetSchema()); err != nil {
		http.Error(w, `"JSON validation error"`, http.StatusBadRequest)
		return nil, false
	}

	return body, true
}

func genRandName() (string, error) {
	len, errInt := rand.Int(rand.Reader, big.NewInt(10)) // Length of token should be between 10 and 20
	if errInt != nil {
		return "", errInt
	}
	len.Add(len, big.NewInt(10))

	byteArray := make([]byte, int(len.Int64()))
	_, err := rand.Read(byteArray)
	if err != nil {
		panic(err)
	}

	return base64.RawStdEncoding.EncodeToString(byteArray), nil
}
