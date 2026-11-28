package model

import "encoding/json"

// StatementMapping is a saved named statement-column mapping. Spec is opaque
// JSON owned by the frontend (roles by printed label, amount mode, date
// format); the backend only checks that it is an object under 8 KB.
type StatementMapping struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	Spec      json.RawMessage `json:"spec"`
	CreatedAt string          `json:"createdAt"`
	UpdatedAt string          `json:"updatedAt"`
}

// ListStatementMappings is the GET /api/statement-mappings response.
type ListStatementMappings struct {
	Mappings []*StatementMapping `json:"mappings"`
}
