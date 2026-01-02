package document

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestDocument_GetContent(t *testing.T) {
	content := []byte(`{"key": "value"}`)
	doc := &Document{content: content}

	if !reflect.DeepEqual(doc.GetContent(), content) {
		t.Errorf("GetContent() = %v, want %v", doc.GetContent(), content)
	}
}

func TestDocument_ApplyPatches_ObjectAdd(t *testing.T) {
	content := []byte(`{"key": "value"}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ObjectAdd", "path": "/newKey", "value": "newValue"}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err != nil {
		t.Errorf("ApplyPatches() error = %v", err)
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	if updatedContent["newKey"] != "newValue" {
		t.Errorf("ObjectAdd did not apply correctly. Got %v, want %v", updatedContent["newKey"], "newValue")
	}
}

func TestDocument_ApplyPatches_ArrayAdd(t *testing.T) {
	content := []byte(`{"arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayAdd", "path": "/arrayKey", "value": 4}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err != nil {
		t.Errorf("ApplyPatches() error = %v", err)
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	array, ok := updatedContent["arrayKey"].([]interface{})
	if !ok {
		t.Errorf("Expected arrayKey to be an array, got %T", updatedContent["arrayKey"])
	}

	if len(array) != 4 || array[3] != float64(4) {
		t.Errorf("ArrayAdd did not apply correctly. Got %v, want %v", array, []interface{}{1, 2, 3, 4})
	}
}

func TestDocument_ApplyPatches_ArrayRemove(t *testing.T) {
	content := []byte(`{"arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayRemove", "path": "/arrayKey", "value": 2}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err != nil {
		t.Errorf("ApplyPatches() error = %v", err)
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	array, ok := updatedContent["arrayKey"].([]interface{})
	if !ok {
		t.Errorf("Expected arrayKey to be an array, got %T", updatedContent["arrayKey"])
	}

	if len(array) != 2 || array[0] != float64(1) || array[1] != float64(3) {
		t.Errorf("ArrayRemove did not apply correctly. Got %v, want %v", array, []interface{}{1, 3})
	}
}

func TestDocument_ApplyPatches_ArrayRemove_NonExistentValue(t *testing.T) {
	content := []byte(`{"arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayRemove", "path": "/arrayKey", "value": 4}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error when removing non-existent value, got nil")
	}
}

func TestDocument_ApplyPatches_ArrayAdd_DuplicateValue(t *testing.T) {
	content := []byte(`{"arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayAdd", "path": "/arrayKey", "value": 2}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error when adding duplicate value, got nil")
	}
}

func TestDocument_ApplyPatches_InvalidPath(t *testing.T) {
	content := []byte(`{"key": "value"}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ObjectAdd", "path": "/nonExistent/subKey", "value": "newValue"}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error for invalid path, got nil")
	}
}

func TestDocument_ApplyPatches_InvalidIndex(t *testing.T) {
	content := []byte(`{"arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayAdd", "path": "/arrayKey/5", "value": 4}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error for out-of-bounds index, got nil")
	}
}

func TestDocument_ApplyPatches_IncorrectDataType(t *testing.T) {
	content := []byte(`{"key": "value"}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ObjectAdd", "path": "/key", "value": 123}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error for incorrect data type, got nil")
	}
}

func TestDocument_ApplyPatches_MultiplePatches(t *testing.T) {
	content := []byte(`{"key": "value", "arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[
		{"op": "ObjectAdd", "path": "/newKey", "value": "newValue"},
		{"op": "ArrayAdd", "path": "/arrayKey", "value": 4},
		{"op": "InvalidOp", "path": "/key", "value": "shouldFail"}
	]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error due to invalid operation in patches, got nil")
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	if updatedContent["newKey"] != "newValue" {
		t.Errorf("Expected 'newKey' to be 'newValue', got %v", updatedContent["newKey"])
	}

	array, ok := updatedContent["arrayKey"].([]interface{})
	if !ok {
		t.Errorf("Expected 'arrayKey' to be an array, got %T", updatedContent["arrayKey"])
	}

	if len(array) != 4 || array[3] != float64(4) {
		t.Errorf("ArrayAdd did not apply correctly before error. Got %v, want %v", array, []interface{}{1, 2, 3, 4})
	}
}

func TestDocument_ApplyPatches_IncompatibleType(t *testing.T) {
	content := []byte(`{"key": "value"}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayAdd", "path": "/key", "value": "newValue"}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error when performing ArrayAdd on non-array, got nil")
	}
}

func TestDocument_ApplyPatches_NestedObjectAdd(t *testing.T) {
	content := []byte(`{"parent": {"child": {"key": "value"}}}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ObjectAdd", "path": "/parent/child/newKey", "value": "newValue"}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err != nil {
		t.Errorf("ApplyPatches() error = %v", err)
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	parent, ok := updatedContent["parent"].(map[string]interface{})
	if !ok {
		t.Errorf("Expected 'parent' to be an object, got %T", updatedContent["parent"])
	}

	child, ok := parent["child"].(map[string]interface{})
	if !ok {
		t.Errorf("Expected 'child' to be an object, got %T", parent["child"])
	}

	if child["newKey"] != "newValue" {
		t.Errorf("Nested ObjectAdd did not apply correctly. Got %v, want %v", child["newKey"], "newValue")
	}
}

func TestDocument_ApplyPatches_ArrayAdd_InvalidValueType(t *testing.T) {
	content := []byte(`{"arrayKey": [1, 2, 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayAdd", "path": "/arrayKey", "value": {"invalid": "object"}}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err != nil {
		t.Errorf("Expected no error when adding an object to an array, got %v", err)
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	array, ok := updatedContent["arrayKey"].([]interface{})
	if !ok {
		t.Errorf("Expected 'arrayKey' to be an array, got %T", updatedContent["arrayKey"])
	}

	if len(array) != 4 {
		t.Errorf("Expected array length 4, got %d", len(array))
	}

	lastElement, ok := array[3].(map[string]interface{})
	if !ok {
		t.Errorf("Expected last element to be an object, got %T", array[3])
	}

	if lastElement["invalid"] != "object" {
		t.Errorf("ArrayAdd did not apply correctly. Got %v, want %v", lastElement["invalid"], "object")
	}
}

func TestDocument_ApplyPatches_ArrayRemove_DifferentType(t *testing.T) {
	content := []byte(`{"arrayKey": [1, "2", 3]}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayRemove", "path": "/arrayKey", "value": 2}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error when removing value of different type, got nil")
	}
}

func TestDocument_ApplyPatches_EmptyPath(t *testing.T) {
	content := []byte(`{"key": "value"}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ObjectAdd", "path": "", "value": {"newKey": "newValue"}}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err != nil {
		t.Errorf("Expected no error when adding to root, got %v", err)
	}

	var updatedContent map[string]interface{}
	err = json.Unmarshal(doc.content, &updatedContent)
	if err != nil {
		t.Errorf("Unable to unmarshal updated content: %v", err)
	}

	if updatedContent["newKey"] != "newValue" {
		t.Errorf("ObjectAdd to root did not apply correctly. Got %v, want %v", updatedContent["newKey"], "newValue")
	}
}

func TestDocument_ApplyPatches_RemoveFromObject(t *testing.T) {
	content := []byte(`{"key1": "value1", "key2": "value2"}`)
	doc := &Document{content: content}

	patches := []byte(`[{"op": "ArrayRemove", "path": "/key1", "value": "value1"}]`)

	err := doc.ApplyPatches(patches, "", "testuser")
	if err == nil {
		t.Errorf("Expected error when removing from object using ArrayRemove, got nil")
	}
}
