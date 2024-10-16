// Package interfaces defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package interfaces

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
	GetReturnPath() string
	GetCollection(name string) DocumentContainer
	AddCollection(name string, coll DocumentContainer)
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte, returnPath string) Document
}
