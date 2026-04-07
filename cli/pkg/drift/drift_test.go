package drift

import (
	"testing"

	"github.com/aryanugroho/deskribe/cli/pkg/spec"
	"github.com/stretchr/testify/assert"
)

func TestDiffSpec(t *testing.T) {
	oldSpec := &spec.DeskribeSpec{
		API: spec.APISpec{
			Routes: []spec.RouteSpec{
				{Method: "GET", Path: "/users"},
				{Method: "POST", Path: "/users"},
			},
		},
		Database: spec.DatabaseSpec{
			Tables: []spec.TableDef{
				{
					Name: "users",
					Fields: []spec.Field{
						{Name: "id", Type: "uuid"},
						{Name: "email", Type: "string"},
					},
				},
				{
					Name: "old_stuff",
					Fields: []spec.Field{
						{Name: "data", Type: "jsonb"},
					},
				},
			},
		},
	}

	newSpec := &spec.DeskribeSpec{
		API: spec.APISpec{
			Routes: []spec.RouteSpec{
				{Method: "GET", Path: "/users"},
				{Method: "DELETE", Path: "/users"}, // added DELETE, removed POST
			},
		},
		Database: spec.DatabaseSpec{
			Tables: []spec.TableDef{
				{
					Name: "users",
					Fields: []spec.Field{
						{Name: "id", Type: "uuid"},     
						{Name: "email", Type: "varchar"}, // type changed
						{Name: "name", Type: "string"},   // field added
					},
				},
				{
					Name: "orders", // new table
					Fields: []spec.Field{
						{Name: "id", Type: "uuid"},
					},
				},
			},
		},
	}

	changes := DiffSpec(oldSpec, newSpec)
	
	assert.Contains(t, changes, "+ Added API Route: [DELETE] /users")
	assert.Contains(t, changes, "- Removed API Route: [POST] /users")
	
	assert.Contains(t, changes, "  + Added Field 'name' (string) to Table 'users'")
	assert.Contains(t, changes, "  ~ Modified Field 'email' on Table 'users' from string to varchar")

	assert.Contains(t, changes, "+ Added Database Table: orders")
	assert.Contains(t, changes, "- Dropped Database Table: old_stuff")
}
