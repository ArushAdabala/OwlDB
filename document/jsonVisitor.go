package document

import (
	"errors"
	"log/slog"
	"strconv"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

// patchVisitor is a visitor that processes a patch on a JSON object
type patchVisitor struct {
	path      []string
	pathIndex int
	op        string
	value     jsondata.JSONValue
}

// createPatchVisitor creates a patchVisitor from a patch
// The patchVisitor is used to process the patch on a JSON object
func createPatchVisitor(p patch) patchVisitor {
	nodes := strings.Split(strings.Trim(p.Path, "/"), "/")
	if len(nodes) == 1 && nodes[0] == "" {
		nodes = []string{""}
	}

	for i, part := range nodes {
		nodes[i] = strings.ReplaceAll(strings.ReplaceAll(part, "~1", "/"), "~0", "~")
	}

	if p.Path == "" {
		nodes = []string{}
	}
	return patchVisitor{path: nodes, pathIndex: 0, op: p.Op, value: p.Value}
}

// getCurrentPath returns the current path element
func (v *patchVisitor) getCurrentPath() (string, error) {
	if v.pathIndex >= len(v.path) {
		return "no more path elements", errors.New("no more path elements")
	}
	return v.path[v.pathIndex], nil
}

// moveToNextPath moves to the next path element
func (v *patchVisitor) moveToNextPath() {
	v.pathIndex++
}

// Process JSON Map by iterating through map and calling Accept
// The Map function implements the Map function defined in the Visitor interface
func (v patchVisitor) Map(m map[string]jsondata.JSONValue) (jsondata.JSONValue, error) {
	// Create a JSONValue from the map
	data, _ := jsondata.NewJSONValue(m)
	key, err := v.getCurrentPath()
	slog.Info("key is ", "key", key)
	if err != nil {
		return data, err
	}

	// Move to the next path element
	v.moveToNextPath()
	destination := false
	if v.pathIndex >= len(v.path) && !(v.op == "ArrayAdd" || v.op == "ArrayRemove") {
		destination = true
	}

	// Check if the key exists in the map
	val, exists := m[key]
	if destination {
		// If the key does not exist and the operation is ObjectAdd, add the key to the map
		if v.op == "ObjectAdd" {
			if exists {
				return data, nil
			}
			m[key] = v.value
			data, _ = jsondata.NewJSONValue(m)
			return data, nil
		} else {
			return data, errors.New("incompatible operation on object")
		}
	} else if exists {
		// If the key exists, call Accept on the value
		m[key], err = jsondata.Accept(val, v)
		data, _ = jsondata.NewJSONValue(m)
		return data, err
	} else {
		return data, errors.New("path not found")
	}
}

// Process JSON slice by iterating through slice and calling Accept
func unique(s []jsondata.JSONValue, value jsondata.JSONValue) (bool, int) {
	for index, val := range s {
		if val.Equal(value) {
			return false, index
		}
	}
	return true, -1
}

// Process JSON slice by iterating through slice and calling Accept
// The Slice function implements the Slice function defined in the Visitor interface
func (v patchVisitor) Slice(s []jsondata.JSONValue) (jsondata.JSONValue, error) {
	// Create a JSONValue from the slice
	data, _ := jsondata.NewJSONValue(s)
	if v.pathIndex < len(v.path) {
		// Get the key from the current path element
		key, err := v.getCurrentPath()
		if err != nil {
			return data, err
		}

		// Move to the next path element
		v.moveToNextPath() // Move to the next path element
		index, err := strconv.Atoi(key)
		if err != nil || index < 0 || index >= len(s) {
			return data, errors.New("invalid array index")
		}

		// Call Accept on the value at the index
		s[index], err = jsondata.Accept(s[index], v)
		if err != nil {
			return data, err
		}
		return jsondata.NewJSONValue(s)
	}

	var unique bool
	var idx int
	var set bool

	// Check if the value exists in the slice
	for index, val := range s {
		if val.Equal(v.value) {
			unique = false
			idx = index
			set = true
			break
		}
	}
	if set == false {
		unique = true
		idx = -1
	}

	// Perform the operation on the slice
	switch v.op {
	case "ArrayAdd":
		// If the value does not exist in the slice and the operation is ArrayAdd, add the value to the slice
		if unique {
			s = append(s, v.value)
			return jsondata.NewJSONValue(s)
		} else {
			return data, errors.New("value already exists in array")
		}
	case "ArrayRemove":
		// If the value exists in the slice and the operation is ArrayRemove, remove the value from the slice
		if unique {
			return data, errors.New("array does not contain value")
		} else {
			s = append(s[:idx], s[idx+1:]...)
			return jsondata.NewJSONValue(s)
		}
	}
	return data, errors.New("incorrect operation on slice")
}

// Process JSON bool by printing bool
func (v patchVisitor) Bool(b bool) (jsondata.JSONValue, error) {
	return jsondata.NewJSONValue(b)
}

// Process JSON float
func (v patchVisitor) Float64(f float64) (jsondata.JSONValue, error) {
	val, _ := jsondata.NewJSONValue(f)
	return val, nil
}

// Process JSON string
func (v patchVisitor) String(s string) (jsondata.JSONValue, error) {
	val, _ := jsondata.NewJSONValue(s)
	return val, nil
}

// Process JSON null value
func (v patchVisitor) Null() (jsondata.JSONValue, error) {
	return jsondata.NewJSONValue(nil)
}
