package document

import (
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

type Document struct {
	mu      sync.Mutex
	content string
}

func (doc Document) GetContent() string {
	return doc.content
}

type docFactory struct {
}

func NewFactory() *docFactory {
	odbf := &docFactory{}
	return odbf
}

func (f docFactory) CreateDocument(content string) documentinterface.Document {
	newDoc := Document{
		content: content,
	}
	return newDoc
}
