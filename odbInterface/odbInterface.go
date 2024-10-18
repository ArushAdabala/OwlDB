// Package odbInterface defines the interface for the overarching owlDB system,
// with functions to be implemented by the concrete owlDB for management and access purposes.
package odbInterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
)

// Defines methods for requests regarding databases.
type OwlDB interface {
	AddDatabase(name string, db interfaces.DocumentContainer) bool
	DeleteDatabase(name string)
	GetDatabase(name string) interfaces.DocumentContainer
	NewServeMux(routeFunc, authFunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
}

// Defines method for creating a new OwlDB.
type OwlDBFactory interface {
	CreateOwlDB() OwlDB
}
