// Package docs holds the API's OpenAPI 3.1 description, made by `make swag`
// from the handlers' annotations (swag, then tools/openapi31) and committed.
package docs

import _ "embed"

// OpenAPI is openapi.json, served at /api/v1/openapi.json.
//
//go:embed openapi.json
var OpenAPI []byte
