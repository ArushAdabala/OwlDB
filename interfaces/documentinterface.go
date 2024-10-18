// Package interfaces defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package interfaces

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetReturnPath() string
	GetCollection(name string) DocumentContainer
	AddCollection(name string, coll DocumentContainer)
	GetFullPath() string
	//GetDocSubscriber(token string) DocumentSubscription
	MarshalJSON() ([]byte, error)
}

// type DocumentSubscription interface {
// 	Subscribe(token string)
// 	Notify()
// }

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte, returnPath, fullPath string) Document
}

type Metadata interface {
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
	SetLastModifiedBy(name string)
	SetLastModifiedAt(time int)
}
