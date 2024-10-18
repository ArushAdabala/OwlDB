package usertoken

import (
	"os"
	"testing"
	"time"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

func TestAddToken(t *testing.T) {
	ut := &UserTokenMap{
		userTokens: skiplist.NewSkipList[string, string](16, 0.5),
	}

	username := "testUser"
	token := "testToken"

	// Add token
	if !ut.AddToken(username, token) {
		t.Errorf("Expected to add token for user %s, but failed", username)
	}

	// Check if the token is retrievable
	retrievedToken := ut.GetToken(username)
	if retrievedToken != token {
		t.Errorf("Expected token %s, got %s", token, retrievedToken)
	}

	// Verify that the token exists
	if !ut.ContainsToken(token) {
		t.Errorf("Expected token %s to exist, but it does not", token)
	}

	// Simulate token expiration by directly calling RemoveToken
	ut.RemoveToken(token)

	// Verify that the token has been removed
	if ut.ContainsToken(token) {
		t.Errorf("Expected token %s to be removed after expiration, but it still exists", token)
	}
}

func TestAddFileToken(t *testing.T) {
	// Create a temporary JSON file with tokens
	file, err := os.CreateTemp("", "tokens.json")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file.Name())

	// Write test tokens to the file
	_, err = file.WriteString(`{"user1":"token1", "user2":"token2"}`)
	if err != nil {
		t.Fatal(err)
	}

	ut := &UserTokenMap{
		userTokens: skiplist.NewSkipList[string, string](16, 0.5),
	}

	// Add tokens from the file
	ut.AddFileToken(file.Name())

	// Check if the tokens are retrievable
	if token := ut.GetToken("user1"); token != "token1" {
		t.Errorf("Expected token for user1 to be token1, got %s", token)
	}
	if token := ut.GetToken("user2"); token != "token2" {
		t.Errorf("Expected token for user2 to be token2, got %s", token)
	}
}

func TestRemoveToken(t *testing.T) {
	ut := &UserTokenMap{
		userTokens: skiplist.NewSkipList[string, string](16, 0.5),
	}

	username := "testUser"
	token := "testToken"

	// Add token
	ut.AddToken(username, token)

	// Remove token
	ut.RemoveToken(token)

	// Verify that the token has been removed
	if ut.ContainsToken(token) {
		t.Errorf("Expected token %s to be removed, but it still exists", token)
	}
}

func TestGetUsername(t *testing.T) {
	ut := &UserTokenMap{
		userTokens: skiplist.NewSkipList[string, string](16, 0.5),
	}

	username := "testUser"
	token := "testToken"

	// Add token
	ut.AddToken(username, token)

	// Get username by token
	retrievedUsername := ut.GetUsername(token)
	if retrievedUsername != username {
		t.Errorf("Expected username %s, got %s", username, retrievedUsername)
	}

	// Remove token
	ut.RemoveToken(token)

	// Verify that username retrieval returns empty string
	retrievedUsername = ut.GetUsername(token)
	if retrievedUsername != "" {
		t.Errorf("Expected empty username for removed token, got %s", retrievedUsername)
	}
}

func TestGetToken(t *testing.T) {
	ut := &UserTokenMap{
		userTokens: skiplist.NewSkipList[string, string](16, 0.5),
	}

	username := "testUser"
	token := "testToken"

	// Add a token for the user
	if !ut.AddToken(username, token) {
		t.Errorf("Expected to add token for user %s, but failed", username)
	}

	// Valid Retrieval Test
	retrievedToken := ut.GetToken(username)
	if retrievedToken != token {
		t.Errorf("Expected token %s, got %s", token, retrievedToken)
	}

	// Non-existent User Test
	retrievedToken = ut.GetToken("nonExistentUser")
	if retrievedToken != "" {
		t.Errorf("Expected empty token for non-existent user, got %s", retrievedToken)
	}

	// Wait for the token to expire
	var wg sync.WaitGroup
	wg.Add(1)
	f := func() {
		defer wg.Done()
		ut.RemoveToken(token) // Ensure the token is removed after the delay
	}
	time.AfterFunc(1*time.Millisecond, f)

	// Wait for expiration logic to run
	wg.Wait()

	// Token Expiration Test
	retrievedToken = ut.GetToken(username)
	if retrievedToken != "" {
		t.Errorf("Expected empty token for user %s after expiration, got %s", username, retrievedToken)
	}
}

func TestContainsToken(t *testing.T) {
	ut := &UserTokenMap{
		userTokens: skiplist.NewSkipList[string, string](16, 0.5),
	}

	token := "testToken"

	// Initially, it should not contain the token
	if ut.ContainsToken(token) {
		t.Errorf("Expected token %s to not exist, but it does", token)
	}

	// Add token
	ut.AddToken("testUser", token)

	// It should contain the token now
	if !ut.ContainsToken(token) {
		t.Errorf("Expected token %s to exist, but it does not", token)
	}
}