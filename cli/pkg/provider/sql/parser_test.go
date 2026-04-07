package sql

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractDatabase(t *testing.T) {
	tempDir := t.TempDir()
	schemaPath := filepath.Join(tempDir, "migration.sql")

	schemaData := `
-- Setup Tables
CREATE TABLE "users" (
    "id" uuid PRIMARY KEY,
    "email" citext UNIQUE NOT NULL,
    "created_at" timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE "orders" (
    "id" serial PRIMARY KEY,
    "user_id" uuid NOT NULL,
    "total" numeric(10,2) NOT NULL,
    FOREIGN KEY ("user_id") REFERENCES "users" ("id")
);

-- Establish specific indexes subsequently
CREATE UNIQUE INDEX "idx_user_email" ON "users" ("email");
CREATE INDEX idx_orders_amount ON orders (total, user_id);
`
	err := os.WriteFile(schemaPath, []byte(schemaData), 0644)
	require.NoError(t, err)

	parser := &Parser{}
	assert.Equal(t, "sql", parser.Name())

	dbSpec, err := parser.ExtractDatabase([]string{schemaPath})
	require.NoError(t, err)
	require.NotNil(t, dbSpec)

	assert.Equal(t, "sql", dbSpec.Source)
	require.Len(t, dbSpec.Tables, 2)

	// Users table verification
	usersTable := dbSpec.Tables[0]
	assert.Equal(t, "users", usersTable.Name)
	assert.Len(t, usersTable.Fields, 3)
	assert.Equal(t, "email", usersTable.Fields[1].Name)
	assert.Equal(t, "citext", usersTable.Fields[1].Type)

	require.Len(t, usersTable.Indexes, 1)
	assert.Equal(t, "idx_user_email", usersTable.Indexes[0].Name)
	assert.Equal(t, true, usersTable.Indexes[0].Unique)
	assert.Contains(t, usersTable.Indexes[0].Fields, "email")

	// Orders table verification
	ordersTable := dbSpec.Tables[1]
	assert.Equal(t, "orders", ordersTable.Name)
	require.Len(t, ordersTable.Indexes, 1)
	assert.Equal(t, "idx_orders_amount", ordersTable.Indexes[0].Name)
	assert.Equal(t, false, ordersTable.Indexes[0].Unique)
	assert.Equal(t, []string{"total", "user_id"}, ordersTable.Indexes[0].Fields)

	// Relations testing mapping back natively to FOREIGN KEY extraction
	require.Len(t, dbSpec.Relations, 1)
	assert.Equal(t, "orders.user_id", dbSpec.Relations[0].From)
	assert.Equal(t, "users", dbSpec.Relations[0].To)
	assert.Equal(t, 1.0, dbSpec.Relations[0].Confidence)
}
