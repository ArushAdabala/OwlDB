package odbInterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/doccontainerinterface"
)

// Defines methods for requests regarding databases.
type OwlDB interface {
	AddDatabase(name string, db doccontainerinterface.DocumentContainer)
	GetDatabase(name string) doccontainerinterface.DocumentContainer
	NewServeMux(routeFunc, authFunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
}

// Defines method for creating a new OwlDB.
type OwlDBFactory interface {
	CreateOwlDB() OwlDB
}
