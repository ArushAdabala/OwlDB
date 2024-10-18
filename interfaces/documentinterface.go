// Package interfaces defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package interfaces

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetReturnPath() string
	SetReturnPath(path string)
	GetCollection(name string) DocumentContainer
	AddCollection(name string, coll DocumentContainer)
	GetFullPath() string
	SetFullPath(path string)
	Marshaller() DocContent
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte, returnPath, fullPath string, username string) Document
}

type DocContent interface {
	GetContentPath() string
}
