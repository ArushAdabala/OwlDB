package sseinterface

type EventManager interface {
	Subscribe(name string)
	Notify()
}
