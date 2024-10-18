// Package document implements the document interface functions on the document
// structure.
package document

import (
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/validator"
)

type patch struct {
	Op    string             `json:"op"`
	Path  string             `json:"path"`
	Value jsondata.JSONValue `json:"value"`
}

// A Document consists of its JSON content, the unalterable metadata, and its
// associated collections.
type Document struct {
	content    []byte
	metadata   Metadata
	colls      *skiplist.SkipList[string, interfaces.DocumentContainer]
	returnPath string // This is the path that is returned when making a GET request where documents are returned.
}

// metadata is the data which is set upon a document's creation, and always
// remains part of that document.
type Metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

type DocContents struct {
	Path string             `json:"path"`
	Doc  jsondata.JSONValue `json:"doc"`
	Meta Metadata           `json:"meta"`
}

// GetContent gets a document's content.
func (doc *Document) GetContent() []byte {
	return doc.content
}

// GetCreatedBy gets the user who created the document.
func (md *Metadata) GetCreatedBy() string {
	return md.createdBy
}

// GetCreatedAt gets the timestamp of when the document was created.
func (md *Metadata) GetCreatedAt() int {
	return md.createdAt
}

// GetLastModifiedBy gets the user who last modified the document.
func (md *Metadata) GetLastModifiedBy() string {
	return md.lastModifiedBy
}

// GetLastModifiedAt gets the timestamp of when the document was last modified.
func (md *Metadata) GetLastModifiedAt() int {
	return md.lastModifiedAt
}

// GetReturnPath gets the path which is part of the response on a GET request.
func (doc *Document) GetReturnPath() string {
	return doc.returnPath
}

// GetCollection gets the collection in the document's map of collections associated
// with name.
func (doc *Document) GetCollection(name string) interfaces.DocumentContainer {
	coll, found := doc.colls.Find(name)
	if !found {
		return nil
	}

	return coll
}

// AddCollection adds coll to the document's map of collections associated with name.
func (doc *Document) AddCollection(name string, coll interfaces.DocumentContainer) {
	doc.colls.Upsert(name, func(key string, currValue interfaces.DocumentContainer, exists bool) (interfaces.DocumentContainer, error) {
		return coll, nil
	})
}

// AddCollection adds coll to the document's map of collections associated with name.
func (doc *Document) DeleteCollection(name string) {
	doc.colls.Remove(name)
}

func (doc *Document) Marshaller() interfaces.DocContent {
	var jsonVal jsondata.JSONValue
	if err := json.Unmarshal(doc.GetContent(), &jsonVal); err != nil {
		slog.Error("Errored while unmarshalling a single document", "doc contents", doc.GetContent(), "error", err.Error())
		//http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	var docContents = DocContents{
		Path: doc.GetReturnPath(),
		Doc:  jsonVal,
		Meta: doc.metadata,
	}

	return docContents
}

// ApplyPatches applies a series of JSON patches to the document's content.
// The patches are provided in JSON format and are applied sequentially.
func (doc *Document) ApplyPatches(patchJSONData []byte, schemaPath string) error {
	// Unmarshal JSON patch data into a slice of patch structs.
	var patches []patch
	var err error
	if err := json.Unmarshal(patchJSONData, &patches); err != nil {
		return errors.New("invalid patch format: " + err.Error())
	}

	// Unmarshal the document's content into a JSONValue.
	var content jsondata.JSONValue
	err = json.Unmarshal(doc.content, &content)
	if err != nil {
		return err
	}

	// Apply each patch to the document
	for _, p := range patches {
		// Create a patch visitor for the current patch
		patchVisitor := createPatchVisitor(p)
		content, err = jsondata.Accept(content, patchVisitor)
		if err != nil {
			return err
		}
	}

	// Marshal the updated JSON data
	updatedData, err := json.Marshal(content)
	if err != nil {
		return err
	}

	// Update the document's contents and metadata
	slog.Info("schemaPath is ", "schemaPath", schemaPath)
	if docBodyCheck(updatedData, schemaPath) {
		doc.content = updatedData
		doc.metadata = Metadata{
			createdBy:      "default",
			createdAt:      int(time.Now().UnixMilli()),
			lastModifiedBy: "default",
			lastModifiedAt: int(time.Now().UnixMilli()),
		}
		return err
	}
	return err
}

// Factory for making document instances.
type docFactory struct {
}

// Creates and returns new instance of docFactory.
func NewFactory() *docFactory {
	docf := &docFactory{}
	return docf
}

// Creates and returns a new document instance.
func (f docFactory) CreateDocument(content []byte, returnPath string) interfaces.Document {
	newDoc := Document{
		content: content,
		metadata: Metadata{
			createdBy:      "default",
			createdAt:      int(time.Now().UnixMilli()),
			lastModifiedBy: "default",
			lastModifiedAt: int(time.Now().UnixMilli()),
		},
		colls:      skiplist.NewSkipList[string, interfaces.DocumentContainer](16, 0.5),
		returnPath: returnPath,
	}
	return &newDoc
}

// docBodyCheck is a helper function which handles the validating of a document body
// if the current request is a PUT or PATCH on a document. The schemaPath must be
// a non-empty string, and this function will return the body if it matches the schema.
func docBodyCheck(content []byte, schemaPath string) bool {
	var jsonValue jsondata.JSONValue
	if err := json.Unmarshal(content, &jsonValue); err != nil {
		return false
	}

	validator, err := validator.NewJSONSchemaValidator(schemaPath)
	if err != nil {
		return false
	}

	if err := jsonValue.Validate(validator.GetSchema()); err != nil {
		return false
	}

	return true
}
