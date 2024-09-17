// This file is a skeleton for your project. You should replace this
// comment with true documentation.

// event package may make sense to have multiple files in one package
package main

import (
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/requests"
)

// OH: what do we need for the flags for check-in? is what we have here correct (including commented out)?
func main() {
	// makes sense to have one handler; maybe use interface to pass to appropriate structure (database, document, collection)
	handler := requests.New()
	var err error
	var portNum = flag.String("p", "3318", "help message for flag n")
	//What to do with the schema and token flags?
	// for schema, default is ""; if user gives "", send an error
	var schemaFlag = flag.String("s", "", "JSON schema flag")
	if *schemaFlag == "" {
		slog.Error("bad schema")
	}
	flag.Parse()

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
	err = server.ListenAndServe()
	if err != nil && err != http.ErrServerClosed {
		slog.Error("Server closed", "error", err)
	} else {
		slog.Info("Server closed", "error", err)
	}
}
