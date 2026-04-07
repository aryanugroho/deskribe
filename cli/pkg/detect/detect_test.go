package detect

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScan(t *testing.T) {
	// Setup mock workspace
	tempDir := t.TempDir()

	// Write go.mod with gin and chi
	goModData := `
module github.com/testcase
go 1.20
require (
	github.com/gin-gonic/gin v1.9.1
	github.com/go-chi/chi/v5 v5.0.12
)
`
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "go.mod"), []byte(goModData), 0644))

	// Write package.json with express
	pkgJsonData := `{"dependencies": {"express": "^4.18"}}`
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "package.json"), []byte(pkgJsonData), 0644))

	// Write dummy prisma schema
	err := os.Mkdir(filepath.Join(tempDir, "prisma"), 0755)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "prisma", "schema.prisma"), []byte("..."), 0644))

	// Run scan
	stack, err := Scan(tempDir)
	require.NoError(t, err)

	assert.True(t, stack.HasGin, "Should detect Gin in go.mod")
	assert.True(t, stack.HasChi, "Should detect Chi in go.mod")
	assert.True(t, stack.HasExpress, "Should detect Express in package.json")
	assert.True(t, stack.HasPrisma, "Should detect Prisma schema")
	assert.False(t, stack.HasSqlc, "Should NOT detect Sqlc")
	assert.False(t, stack.HasNextjs, "Should NOT detect Nextjs")
}

func TestBuildConfig(t *testing.T) {
	stack := &Stack{
		HasGin:    true,
		HasPrisma: true,
	}

	cfg := BuildConfig(stack)
	assert.Equal(t, "gin", cfg.Adapters.Framework)
	assert.Equal(t, "prisma", cfg.Parsers.Database)
	assert.Contains(t, cfg.Parsers.Paths, "prisma/schema.prisma")
}
