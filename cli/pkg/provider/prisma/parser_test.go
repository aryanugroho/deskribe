package prisma

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExtractDatabase(t *testing.T) {
	tempDir := t.TempDir()
	schemaPath := filepath.Join(tempDir, "schema.prisma")

	schemaData := `
datasource db {
  provider = "postgresql"
  url      = env("DATABASE_URL")
}

model User {
  id        String   @id @default(uuid())
  email     String   @unique
  name      String?
  orders    Order[]

  @@index([email], name: "idx_user_email")
}

model Order {
  id        String   @id
  amount    Float
  userId    String
  user      User     @relation(fields: [userId], references: [id])

  @@index([userId, amount])
}
`
	err := os.WriteFile(schemaPath, []byte(schemaData), 0644)
	require.NoError(t, err)

	parser := &Parser{}
	assert.Equal(t, "prisma", parser.Name())

	dbSpec, err := parser.ExtractDatabase([]string{schemaPath})
	require.NoError(t, err)
	require.NotNil(t, dbSpec)

	assert.Equal(t, "prisma", dbSpec.Source)
	require.Len(t, dbSpec.Tables, 2)

	// Validate User table
	userTable := dbSpec.Tables[0]
	assert.Equal(t, "User", userTable.Name)
	assert.Len(t, userTable.Fields, 4)
	assert.Equal(t, "email", userTable.Fields[1].Name)
	assert.Equal(t, "String", userTable.Fields[1].Type)

	require.Len(t, userTable.Indexes, 1)
	assert.Equal(t, "idx_user_email", userTable.Indexes[0].Name)
	assert.Contains(t, userTable.Indexes[0].Fields, "email")

	// Validate Order table
	orderTable := dbSpec.Tables[1]
	assert.Equal(t, "Order", orderTable.Name)
	assert.Len(t, orderTable.Indexes, 1)
	assert.Equal(t, "Order_idx_userId_amount", orderTable.Indexes[0].Name) // Fallback generated name

	// Validate relations
	require.Len(t, dbSpec.Relations, 1)
	assert.Equal(t, "Order.user", dbSpec.Relations[0].From)
	assert.Equal(t, "User", dbSpec.Relations[0].To)
	assert.Equal(t, 1.0, dbSpec.Relations[0].Confidence)
}
