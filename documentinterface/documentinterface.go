package documentinterface

type Document interface {
	GetContent() []byte
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
}

type DocumentFactory interface {
	CreateDocument(content []byte) Document
}
