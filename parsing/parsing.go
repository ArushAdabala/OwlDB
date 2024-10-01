package parsing

import (
	"net/http"
	"strings"
)

const (
	DATABASE   = 0
	DOCUMENT   = 1
	COLLECTION = 2
)

type ParseReqInfo struct {
	ErrString string
	Status    int
	Errored   bool
	Datatype  int
}

// don't actually need all the cases just put and everything else basically
// auth shouldn't happen here, but in the handler
// everything here is just /v1's
func ParseRequest(req string, path []string, method string) ParseReqInfo {
	returnInfo := ParseReqInfo{ErrString: "", Status: 0, Errored: false}
	if strings.Contains(req, "//") && !strings.Contains(req, "///") {
		returnInfo = ParseReqInfo{ErrString: `"bad path: // not allowed"`, Status: http.StatusBadRequest, Errored: true}
		return returnInfo
	} // If this does not return, then whole path should be considered valid actually (except trailing slashes)
	if path[1] != "v1" && path[1] != "auth" {
		// not sure what error this should return so i'll make it up for now
		returnInfo = ParseReqInfo{ErrString: `"you dumb idiot, why'd you not use v1 or auth"`, Status: http.StatusBadRequest, Errored: true}
		return returnInfo
	}
	if method == "PUT" {
		returnInfo.Datatype = parsePut(path)
		return returnInfo
	} else {
		returnInfo.Datatype = parseAll(path)
		return returnInfo
	}
}

func parseAll(path []string) int {
	if len(path) == 4 && path[3] == "" { // GET database request; only valid database
		return DATABASE
	} else if len(path) >= 4 && path[len(path)-1] != "" {
		return DOCUMENT
	} else if len(path) >= 5 && path[len(path)-2] != "" && path[len(path)-1] == "" {
		return COLLECTION
	} else { // what edge cases would go here? need to give correct error messages or update above cases accordingly
		return -1
	}
}

func parsePut(path []string) int {
	if len(path) == 3 && path[2] != "" { // PUT database request; only valid database
		return DATABASE
	} else if len(path) >= 4 && path[len(path)-1] != "" {
		return DOCUMENT
	} else if len(path) >= 5 && path[len(path)-2] != "" && path[len(path)-1] == "" {
		return COLLECTION
	} else {
		return -1
	}
}
