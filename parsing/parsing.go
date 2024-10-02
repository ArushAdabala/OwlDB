package parsing

const (
	DATABASE   = 0
	DOCUMENT   = 1
	COLLECTION = 2
)

// don't actually need all the cases just put and everything else basically
// auth shouldn't happen here, but in the handler
// everything here is just /v1's
func ParseRequest(req string, path []string, method string) int {
	var datatype int
	if method == "PUT" {
		datatype = parsePut(path)
		return datatype
	} else {
		datatype = parseAll(path)
		return datatype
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
