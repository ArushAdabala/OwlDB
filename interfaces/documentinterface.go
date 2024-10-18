// Package interfaces defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package interfaces

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetReturnPath() string
	GetCollection(name string) DocumentContainer
	AddCollection(name string, coll DocumentContainer)
	DeleteCollection(name string)
	Marshaller() DocContent
	ApplyPatches(patchJSONData []byte, schemaPath string) error
}

type DocContent interface {
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte, returnPath string) Document
}
