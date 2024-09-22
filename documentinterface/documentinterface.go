package documentinterface

type Document interface {
	GetContent() string
}

type DocumentFactory interface {
	CreateDocument(content string) Document
}
