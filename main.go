package main

import (
	"flag"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/collection"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/database"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/handler"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odb"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertoken"
)

func main() {
	odbfactory := odb.NewFactory()
	dbfactory := database.NewFactory()
	docfactory := document.NewFactory()
	colfactory := collection.NewFactory()
	tokenfactory := usertoken.NewFactory()
	tslfactory := skiplist.NewFactory[string, string]()
	docslfactory := skiplist.NewFactory[string, containers.Document]()
	containerslfactory := skiplist.NewFactory[string, containers.DocumentContainer]()
	eventslfactory := skiplist.NewFactory[string, []*handler.Subscriber]()
	tokenslfactory := skiplist.NewFactory[string, string]()
	emf := handler.NewEventManagerFactory()

	var portNum = flag.String("p", "3318", "Port number flag")
	var schemaFile = flag.String("s", "", "JSON schema file")
	var tokenFile = flag.String("t", "", "Bearer token file")
	flag.Parse()

	if *schemaFile == "" {
		fmt.Println("Error: JSON schema file must be provided using the -s flag.")
		os.Exit(1)
	}

	utm := tokenfactory.CreateUserTokenMap(tokenslfactory)
	if *tokenFile != "" {
		// add each token from file to utm
		utm.AddFileToken(*tokenFile)
	}

	em := emf.CreateEventManager(eventslfactory)

	handler := handler.New(tslfactory, docslfactory, containerslfactory, odbfactory, colfactory, dbfactory, docfactory, utm, *em, *schemaFile)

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
