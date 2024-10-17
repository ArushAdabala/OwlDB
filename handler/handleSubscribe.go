// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import "github.com/RICE-COMP318-FALL24/owldb-p1group50/sseinterface"

type SubscriptionHandler struct {
	em sseinterface.EventManager
}

func (sh *SubscriptionHandler) HandleSubscribe(subscribedTo string, subscribedType string) {
	sh.em.Subscribe(subscribedTo)
}
