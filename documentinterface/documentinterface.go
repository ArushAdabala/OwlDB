package documentinterface

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte) Document
}
