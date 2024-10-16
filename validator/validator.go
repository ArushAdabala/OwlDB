package validator

import (
	"github.com/santhosh-tekuri/jsonschema/v5"
)

// comment
type Validator interface {
	Validate(any) error
}

// comment
type JSONSchemaValidator struct {
	schema *jsonschema.Schema
}

// comment
func NewJSONSchemaValidator(schemaPath string) (*JSONSchemaValidator, error) {
	schema, err := jsonschema.Compile(schemaPath)
	if err != nil {
		return nil, err
	}

	return &JSONSchemaValidator{schema: schema}, nil
}

// comment
// func (v *JSONSchemaValidator) Validate(data interface{}) error {
// 	return v.schema.Validate(data)
// }

func (v *JSONSchemaValidator) GetSchema() *jsonschema.Schema {
	return v.schema
}
