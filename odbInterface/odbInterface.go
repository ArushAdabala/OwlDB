// Package odbInterface defines the interface for the overarching owlDB system,
// with functions to be implemented by the concrete owlDB for management and access purposes.
package odbInterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// Defines methods for requests regarding databases.
type OwlDB interface {
	AddDatabase(name string, db containers.DocumentContainer) bool
	DeleteDatabase(name string)
	GetDatabase(name string) containers.DocumentContainer
	NewServeMux(routeFunc, authFunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
}

// Defines method for creating a new OwlDB.
type OwlDBFactory interface {
	CreateOwlDB(dbslint skiplistInterface.SkipListFactory[string, containers.DocumentContainer]) OwlDB
}
