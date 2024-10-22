// Package validator provides functionality for validating data against JSON schemas.
package validator

import (
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// Validator defines an interface for data validation.
// It requires the implementation of a Validate method that accepts any data type and returns an error if validation fails.
type Validator interface {
	Validate(any) error
}

// JSONSchemaValidator implements the Validator interface using a JSON schema for validation.
// It holds a reference to a compiled JSON schema.
type JSONSchemaValidator struct {
	schema *jsonschema.Schema
}

// NewJSONSchemaValidator creates a new instance of JSONSchemaValidator.
// It takes a path to a JSON schema file, compiles the schema, and returns an instance of JSONSchemaValidator.
// If the schema compilation fails, it returns an error.
func NewJSONSchemaValidator(schemaPath string) (*JSONSchemaValidator, error) {
	schema, err := jsonschema.Compile(schemaPath)
	if err != nil {
		return nil, err
	}

	return &JSONSchemaValidator{schema: schema}, nil
}

// GetSchema returns the compiled JSON schema used by the JSONSchemaValidator.
func (v *JSONSchemaValidator) GetSchema() *jsonschema.Schema {
	return v.schema
}
