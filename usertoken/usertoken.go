// Package usertoken implements functions defined in the usertokeninterface package
// and the mapping which makes use of those functions to manage the tokens and usernames
// with access to the owlDB.
package usertoken

import (
	"context"
	"encoding/json"
	"os"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/usertokeninterface"
)

// UserTokenMap is a struct containing the mapping of usernames to tokens.
type UserTokenMap struct {
	userTokens skiplistInterface.DBIndex[string, string]
}

// AddToken adds the key, value pair of username, token to the contained
// storage of usernames and their associated tokens. It also lets the caller
// know if the insertion was successful or not.
func (ut *UserTokenMap) AddToken(username string, token string) bool {
	updated, err := ut.userTokens.Upsert(username, func(key string, currValue string, exists bool) (string, error) {
		return token, nil
	})
	// Anonymous function for passing to time.AfterFunc
	f := func() {
		if ut.ContainsToken(token) {
			ut.RemoveToken(token)
		}
	}
	time.AfterFunc(1*time.Hour, f) // After a 1 hour period, the token is deleted from the system
	// Need a way to distinguish between tokens provided by given file and tokens created by POST
	return updated && err == nil
}

func (ut *UserTokenMap) AddFileToken(filename string) {
	var tempMap map[string]string
	contents, err := os.ReadFile(filename)
	if err != nil {
		return
	}
	err = json.Unmarshal(contents, &tempMap)
	if err != nil {
		return
	}

	for un, token := range tempMap {
		ut.userTokens.Upsert(un, func(key string, currValue string, exists bool) (string, error) {
			return token, nil
		})
		f := func() {
			if ut.ContainsToken(token) {
				ut.RemoveToken(token)
			}
		}
		time.AfterFunc(24*time.Hour, f) // After a 24-hour time period, the token is removed from the map
	}
}

// GetToken gets the token associated with the provided username.
func (ut *UserTokenMap) GetToken(username string) string {
	token, found := ut.userTokens.Find(username)
	if !found {
		return ""
	}
	return token
}

// ContainsToken tells the caller if the passed token exists in
// the mapping of usernames to tokens. This function should only be called
// for validating the user.
func (ut *UserTokenMap) ContainsToken(token string) bool {
	results, err := ut.userTokens.Query(context.Background(), "", "�")
	if err != nil {
		return false
	}

	for _, pair := range results {
		atoken := pair.GetValue()
		if atoken == token {
			return true
		}
	}

	return false
}

func (ut *UserTokenMap) GetUsername(token string) string {
	results, err := ut.userTokens.Query(context.Background(), "", "�")
	if err != nil {
		return ""
	}

	for _, pair := range results {
		if pair.GetValue() == token {
			return pair.GetKey()
		}
	}
	return ""
}

// RemoveToken removes the provided token and its associated username
// from the internal mapping if it exists. This function should be called when
// the token has expired inside of AddToken.
func (ut *UserTokenMap) RemoveToken(token string) {
	results, err := ut.userTokens.Query(context.Background(), "", "�")
	if err != nil {
		return
	}

	for _, pair := range results {
		atoken := pair.GetValue()
		if atoken == token {
			ut.userTokens.Remove(pair.GetKey())
		}
	}
}

// userTokenMapFactory is a factory for creating the user token map.
type userTokenMapFactory struct {
}

// NewFactory creates a new factory for the user token map.
func NewFactory() *userTokenMapFactory {
	utmf := &userTokenMapFactory{}
	return utmf
}

// CreateUserTokenMap creates a new user token map.
func (utmf userTokenMapFactory) CreateUserTokenMap(eventslfactory skiplistInterface.SkipListFactory[string, string]) usertokeninterface.TokenInterface {
	newUTMF := &UserTokenMap{
		userTokens: eventslfactory.CreateSkipList(16, 0.5),
	}
	return newUTMF
}
