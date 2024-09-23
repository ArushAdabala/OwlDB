package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/handler"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/owlDB"
)

// OH: what do we need for the flags for check-in? is what we have here correct (including commented out)?
func main() {
	odbfactory := owlDB.NewFactory()
	dbfactory := database.NewFactory()
	docfactory := document.NewFactory()

	handler := handler.New(odbfactory, dbfactory, docfactory)

	var portNum = flag.String("p", "3318", "Port number flag")
	//What to do with the schema and token flags?
	// for schema, default is ""; if user gives "", send an error
	var schemaFlag = flag.String("s", "", "JSON schema flag")
	if *schemaFlag == "" {
		slog.Info("no schema")
	}
	// default should be Bearer token given by using Swagger to execute a POST to /auth
	var tokenFlag = flag.String("t", "", "Bearer token flag")
	if *tokenFlag == "" {
		slog.Info("no token")
	}
	flag.Parse()

	slog.Info("we are gonna show you the reg path2")

	server := http.Server{
		Addr:    ":" + *portNum,
		Handler: handler,
	}

	// The following code should go last and remain unchanged.
	// Note that you must actually initialize 'server' and 'port'
	// before this.  Note that the server is started below by
	// calling ListenAndServe.  You must not start the server
	// before this.

	// signal.Notify requires the channel to be buffered
	ctrlc := make(chan os.Signal, 1)
	signal.Notify(ctrlc, os.Interrupt, syscall.SIGTERM)
	go func() {
		// Wait for Ctrl-C signal
		<-ctrlc
		server.Close()
	}()

	// Start server
	slog.Info("Listening", "port", portNum)
	err := server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("Server closed", "error", err)
	} else {
		slog.Info("Server closed", "error", err)
	}
}
