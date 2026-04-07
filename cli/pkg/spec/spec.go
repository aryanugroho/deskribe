package spec

import "time"

// DeskribeSpec corresponds to the unified `deskribe.json` format.
type DeskribeSpec struct {
	Service     string        `json:"service"`
	Version     string        `json:"version"`
	GeneratedAt time.Time     `json:"generated_at"`
	API         APISpec       `json:"api"`
	Database    DatabaseSpec  `json:"database"`
	Drift       DriftMetadata `json:"drift"`
}

type APISpec struct {
	Source string      `json:"source"` // "gin-adapter", "express"
	Spec   string      `json:"spec"`   // "openapi-3.x"
	Routes []RouteSpec `json:"routes"`
}

// RouteSpec is a simplified OpenAPI path reference
type RouteSpec struct {
	Method         string `json:"method"`
	Path           string `json:"path"`
	RequestSchema  string `json:"request_schema,omitempty"`  // Schema Hint: name of request type
	ResponseSchema string `json:"response_schema,omitempty"` // Schema Hint: name of response type
}

type DatabaseSpec struct {
	Source    string     `json:"source"` // "prisma", "sqlc"
	Tables    []TableDef `json:"tables"`
	Relations []Relation `json:"relations"`
}

type TableDef struct {
	Name    string  `json:"name"`
	Fields  []Field `json:"fields"`
	Indexes []Index `json:"indexes,omitempty"`
}

type Index struct {
	Name   string   `json:"name"`
	Fields []string `json:"fields"`
	Unique bool     `json:"unique"`
}

type Field struct {
	Name string `json:"name"`
	Type string `json:"type"`
}

type Relation struct {
	From       string  `json:"from"`
	To         string  `json:"to"`
	Type       string  `json:"type"`       // "many-to-one"
	Inferred   bool    `json:"inferred"`
	Confidence float64 `json:"confidence"` // 0.0 to 1.0
}

type DriftMetadata struct {
	Status       string   `json:"status"`         // "clean" or "drifted"
	LastCleanSha string   `json:"last_clean_sha"` // git sha
	Changes      []string `json:"changes"`
}
