// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth. handleSSE is a special
// handler for dealing with subscriptions.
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

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/validator"
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// A DocumentHandler is a container of the current document being operated on, the structure
// containing it, and a collection factory for creating a new collection as needed.
// DocumentHandler should only be instantiated inside of HandleColl or HandleDB, and then HandleDoc will
// operate on the DocumentHandler.
type DocumentHandler struct {
	container          containers.DocumentContainer
	doc                containers.Document
	collFactory        containers.CollectionFactory
	docFactory         containers.DocumentFactory
	body               []byte
	eventManager       EventManager
	username           string
	docslfactory       skiplistInterface.SkipListFactory[string, containers.Document]
	containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer]
	schemaPath         string
}

type PatchBody struct {
	Path    string `json:"uri"`
	Updated bool   `json:"patchfailed"`
	Msg     string `json:"message"`
}

const PatchSchema = `{
	"$schema": "http://json-schema.org/draft-07/schema#",
	"type": "array",
	"items": {
	  "type": "object",
	  "required": ["op", "path", "value"],
	  "properties": {
		"op": {
		  "type": "string",
		  "enum": ["ArrayAdd", "ArrayRemove", "ObjectAdd"],
		  "description": "The operation to be performed on the JSON value."
		},
		"path": {
		  "type": "string",
		  "pattern": "^(\/([^/~]|~0|~1)*)*$",
		  "description": "A JSON pointer that specifies the element of the JSON value to be modified."
		},
		"value": {
		  "type": ["object", "array", "string", "number", "boolean", "null"],
		  "description": "The JSON value that should be added or removed."
		}
	  },
	  "additionalProperties": false
	},
	"description": "A JSON schema defining the format for an array of patch operations to modify a JSON document."
  }`

// NewDocumentHandler creates a pointer to a new DocumentHandler with all of its fields initialized
// and returns that DocumentHandler to the caller. None of the parameters passed should be nil.
func NewDocumentHandler(docslfactory skiplistInterface.SkipListFactory[string, containers.Document], containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer], container containers.DocumentContainer, doc containers.Document, collFact containers.CollectionFactory, docFact containers.DocumentFactory, body []byte, em EventManager, username string, schemaPath string) *DocumentHandler {
	return &DocumentHandler{container: container, doc: doc, collFactory: collFact, docFactory: docFact, body: body, eventManager: em, username: username, docslfactory: docslfactory, containerslfactory: containerslfactory, schemaPath: schemaPath}
}

// handleDoc is a handler function which handles requests on documents, or passes on responsibility
// to the collection that follows the document in the path. The url path should be of the structure
// /{docname}/... where the document is the first item in the path after a leading slash.
func (dochandler *DocumentHandler) handleDoc(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error

	slog.Info("Handling document now")

	splitPath := strings.Split(r.URL.Path, "/")
	docname := splitPath[1]
	if len(splitPath) > 3 && splitPath[2] != "" { // collection following document in path
		slog.Info("collection follows document in handledoc")
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+docname) // should start with slash
		collname := splitPath[2]
		coll := dochandler.doc.GetCollection(collname)
		slog.Info("have coll value", "coll", coll)
		if coll == nil { // if this is true, it is either a PUT on a collection or an error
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
			} else if r.Method == http.MethodPatch && splitPath[len(splitPath)-1] == "" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "cannot PATCH collections", http.StatusBadRequest)
				return
			} else if len(splitPath) >= 4 && (r.Method == http.MethodGet || r.Method == http.MethodPatch) { // GET request on a subsequent collection or document
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to retrieve collection %s: not found", collname), http.StatusNotFound)
				return
			} else if len(splitPath) >= 4 && splitPath[len(splitPath)-1] != "" && r.Method == http.MethodPut { // PUT request on a document
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "containing collection/document does not exist", http.StatusNotFound)
				return
			} else if len(splitPath) > 4 && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // PUT request on a future collection
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to create collection: unable to retrieve collection %s: not found", collname), http.StatusNotFound)
				return
			} else if len(splitPath) == 4 && splitPath[3] == "" && r.Method == http.MethodPost {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to create document: unable to retrieve collection %s: not found", collname), http.StatusNotFound)
				return
			} else if len(splitPath) == 4 && splitPath[3] == "" && r.Method == http.MethodPut { // Need to create a new collection
				fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
				fullPath = strings.TrimPrefix(fullPath, "/v1/")
				coll = dochandler.collFactory.CreateCollection(fullPath, dochandler.docslfactory)
				slog.Info("Creating a nonexistent collection", "collname", collname, "coll is still nil", coll == nil)
			} else {
				slog.Info("no cases are matching")
			}
		}
		collhandler := NewCollectionHandler(dochandler.docslfactory, dochandler.containerslfactory, dochandler.doc, coll, dochandler.docFactory, dochandler.collFactory, dochandler.body, dochandler.eventManager, dochandler.username, dochandler.schemaPath)
		slog.Info("Sending to handle collection", "collname", collname, "coll is not nil", coll != nil)
		collhandler.handleColl(w, r) // document will only be followed by collection
		return
	} else if len(splitPath) >= 3 {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		writeError(w, "bad resource path", http.StatusBadRequest)
		return
	}

	slog.Info("Document is end of the path, so processing it now")

	switch r.Method {
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in document put")
		// Handle creating a new document.

		// Check if mode is overwrite or nooverwrite.
		queryParams := r.URL.Query()
		mode := queryParams.Get("mode")
		if mode == "" {
			mode = "overwrite"
		}

		// Get the container, create a new document, and add the document to the container.
		container := dochandler.container
		if container == nil {
			writeError(w, "containing collection/document does not exist", http.StatusNotFound)
			return
		} else {
			existed := false
			if container.GetDocument(w, docname) != nil {
				existed = true
			}

			// Handle "nooverwrite" mode
			if mode == "nooverwrite" && existed {
				// Mode is "nooverwrite" and doucment exists, so do not overwrite.
				writeError(w, "Document already exists, cannot overwrite in 'nooverwrite' mode", http.StatusConflict) // fix message
				return
			}

			doc := dochandler.doc
			ok := container.AddDocument(docname, doc)
			if !ok {
				slog.Error("Did not properly add document", "docname", docname, "doc is not nil", doc != nil)
			}

			// Subscription added
			slog.Info("Going to update subscribers to a document", "path", doc.GetReturnPath())
			go dochandler.eventManager.NotifyDocumentUpdate(doc.GetFullPath(), container.GetDocument(w, docname))
			slog.Info("Finished updating subscribers to a document", "path", doc.GetReturnPath())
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
		w.Header().Set("Access-Control-Allow-Origin", "*")
		slog.Info("Headers have been set in document get")
		var container containers.DocumentContainer
		container = dochandler.container
		if container == nil {
			w.Header().Set("Content-Type", "application/json")
			writeError(w, "not found", http.StatusNotFound)
			return
		} else {
			document := container.GetDocument(w, docname)
			if document == nil {
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to retrieve document %s: not found", docname), http.StatusNotFound)
				return
			} else {
				jsonMessage, err = json.Marshal(document)
				if err != nil {
					w.Header().Set("Content-Type", "application/json")
					slog.Error("Errored while marshalling document in document GET request", "error", err.Error())
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}

				mode := r.URL.Query().Get("mode")
				if mode == "subscribe" {
					providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
					dochandler.eventManager.ServeHTTP(w, r, container.GetDocObject(docname).GetFullPath(), providedtoken, container)
				} else {
					w.Header().Set("Content-Type", "application/json")
				}

				slog.Info("Still setting this status")
				status = http.StatusOK
			}
		}
	case http.MethodPost:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in document post")
		// Handle creating a new document.
		// Get the database, create a new document, and add the document to the database.
		container := dochandler.container
		if container == nil {
			writeError(w, "containing collection/document does not exist", http.StatusNotFound)
			return
		} else {
			slog.Info("About to generate random name")
			// Ensures that the returned token contains acceptable characters.
			randName, err := genRandName()
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			// Ensures document with generated name does not already exist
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
			// Need to update paths to contain name
			slog.Info("post prev ", "full path", doc.GetFullPath())
			slog.Info("post prev ", "return path", doc.GetReturnPath())
			doc.SetFullPath(doc.GetFullPath() + randName)
			doc.SetReturnPath(doc.GetReturnPath() + randName)
			slog.Info("post curr ", "full path", doc.GetFullPath())
			slog.Info("post curr ", "return path", doc.GetReturnPath())
			if strings.Contains(doc.GetFullPath(), "//") {
				doc.SetFullPath(strings.Replace(doc.GetFullPath(), "//", "/", 1))
			}
			if strings.Contains(doc.GetReturnPath(), "//") {
				doc.SetReturnPath(strings.Replace(doc.GetReturnPath(), "//", "/", 1))
			}

			slog.Info("Adding document with randname to container")
			//doc.NewServeMux(docname, router.handleDoc)
			ok := container.AddDocument(randName, doc)
			if !ok {
				slog.Error("Did not properly add document", "docname", docname, "doc is not nil", doc != nil)
			}

			slog.Info("About to notify subscribers of document update")
			go dochandler.eventManager.NotifyDocumentUpdate(doc.GetFullPath(), container.GetDocument(w, randName))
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
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in document delete")
		container := dochandler.container
		if container == nil {
			writeError(w, "containing collection/document does not exist", http.StatusNotFound)
			return
		} else {
			if container.GetDocument(w, docname) == nil {
				writeError(w, "Document does not exist", http.StatusNotFound)
				return
			}
			deleteInfo := container.GetDocObject(docname).GetFullPath()
			container.DeleteDocument(docname)

			go dochandler.eventManager.NotifyDocumentDelete(deleteInfo)
			status = http.StatusNoContent
		}
	case http.MethodPatch:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		patches, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		var jsonValue jsondata.JSONValue
		if err := json.Unmarshal(patches, &jsonValue); err != nil {
			writeError(w, "Invalid JSON", http.StatusBadRequest)
			return
		}
		slog.Info("Here is the unmarshalled login body", "loginBody", jsonValue)

		schemaCompiler := jsonschema.NewCompiler()
		if err := schemaCompiler.AddResource("loginschema.json", strings.NewReader(PatchSchema)); err != nil {
			slog.Error("failed to add login schema resource")
			http.Error(w, `"Internal server error"`, http.StatusInternalServerError)
			return
		}
		schema, err := schemaCompiler.Compile("loginschema.json")
		if err != nil {
			writeError(w, "Failed to load schema", http.StatusBadRequest)
			return
		}
		if err := jsonValue.Validate(schema); err != nil {
			slog.Error("Errored while validating login body", "error", err.Error())
			writeError(w, "JSON validation error", http.StatusBadRequest)
			return
		}

		msg := `"patches applied"`
		updated, err := dochandler.container.UpdateDocument(docname, patches, dochandler.schemaPath, dochandler.username)
		if !updated {
			msg = fmt.Sprintf(`"unable to update document: %s"`, err)
		}

		slog.Info("Notifying subscribers of patch update")
		go dochandler.eventManager.NotifyDocumentUpdate(dochandler.container.GetDocObject(docname).GetFullPath(), dochandler.container.GetDocument(w, docname))
		jsonMessage, err = json.Marshal(PatchBody{
			Path:    r.URL.Path,
			Updated: !updated,
			Msg:     msg,
		})
		if err != nil {
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}
		status = http.StatusOK
	default:
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	slog.Info("Still writing this header")
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

// docBodyCheck is a helper function which handles the validating of a document body
// if the current request is a PUT or PATCH on a document. The schemaPath must be
// a non-empty string, and this function will return the body if it matches the schema.
func docBodyCheck(w http.ResponseWriter, rBody io.ReadCloser, schemaPath string) ([]byte, bool) {
	body, err := io.ReadAll(rBody)
	if err != nil {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		writeError(w, "unable to read body", http.StatusBadRequest)
		return nil, false
	}

	// JSON Schema validation.
	slog.Info("Here is the schema path", "schemaPath", schemaPath)

	var jsonValue jsondata.JSONValue
	if err := json.Unmarshal(body, &jsonValue); err != nil {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		writeError(w, fmt.Sprintf("body is invalid JSON: %v", err), http.StatusBadRequest)
		return nil, false
	}

	slog.Info("This is the jsonvalue to be validated", "doc body", jsonValue)
	validator, err := validator.NewJSONSchemaValidator(schemaPath)
	if err != nil {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		writeError(w, "Failed to load schema", http.StatusBadRequest)
		return nil, false
	}

	slog.Info("This is the schema being validated against", "schema", &validator)
	// This does not give us the required error messages :/
	if err := jsonValue.Validate(validator.GetSchema()); err != nil {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		writeError(w, "JSON validation error", http.StatusBadRequest)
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

	return base64.URLEncoding.EncodeToString(byteArray), nil
}
