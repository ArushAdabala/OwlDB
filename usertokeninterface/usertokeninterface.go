// Package usertokeninterface defines the interface for managing the mapping
// of usernames to their associated tokens.
package usertokeninterface

// Defines functions which a mapping interacting with usernames and tokens must implement.
type TokenInterface interface {
	AddToken(username string, token string) bool
	AddFileToken(filename string)
	GetToken(username string) string
	ContainsToken(token string) bool
	RemoveToken(token string)
	GetUsername(token string) string
}

// Defines the factory for creating the mapping of usernames to their associated tokens.
type UserTokenMapFactory interface {
	CreateUserTokenMap() TokenInterface
}
