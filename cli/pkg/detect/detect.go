package detect

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/aryanugroho/deskribe/cli/pkg/config"
)

// Stack is the result of repository scanning
type Stack struct {
	HasExpress      bool
	HasNestjs       bool
	HasGin          bool
	HasChi          bool
	HasFastapi      bool
	HasPrisma       bool
	HasSqlc         bool
	HasNextjs       bool
}

// Scan determines frameworks and tools present in the current or specified path
func Scan(rootDir string) (*Stack, error) {
	stack := &Stack{}
	
	// Read package.json for Node frameworks
	pkgJsonPath := filepath.Join(rootDir, "package.json")
	if data, err := os.ReadFile(pkgJsonPath); err == nil {
		content := string(data)
		if strings.Contains(content, `"express"`) {
			stack.HasExpress = true
		}
		if strings.Contains(content, `"nestjs"`) || strings.Contains(content, `"@nestjs/core"`) {
			stack.HasNestjs = true
		}
		if strings.Contains(content, `"next"`) {
			stack.HasNextjs = true
		}
	}

	// Read go.mod for Go frameworks
	goModPath := filepath.Join(rootDir, "go.mod")
	if data, err := os.ReadFile(goModPath); err == nil {
		content := string(data)
		if strings.Contains(content, "github.com/gin-gonic/gin") {
			stack.HasGin = true
		}
		if strings.Contains(content, "github.com/go-chi/chi") {
			stack.HasChi = true
		}
	}

	// Python FastAPI detection (requirements.txt or pyproject.toml)
	if data, err := os.ReadFile(filepath.Join(rootDir, "requirements.txt")); err == nil {
		if strings.Contains(string(data), "fastapi") {
			stack.HasFastapi = true
		}
	}
	if data, err := os.ReadFile(filepath.Join(rootDir, "pyproject.toml")); err == nil {
		if strings.Contains(string(data), "fastapi") {
			stack.HasFastapi = true
		}
	}

	// Prisma schema detection
	if fileExists(filepath.Join(rootDir, "schema.prisma")) || fileExists(filepath.Join(rootDir, "prisma", "schema.prisma")) {
		stack.HasPrisma = true
	}

	// Sqlc detection
	if fileExists(filepath.Join(rootDir, "sqlc.yaml")) || fileExists(filepath.Join(rootDir, "sqlc.json")) {
		stack.HasSqlc = true
	}

	return stack, nil
}

// BuildConfig creates a default DeskribeConfig based on stack features
func BuildConfig(stack *Stack) *config.DeskribeConfig {
	cfg := &config.DeskribeConfig{
		Service:   "default-service",
		Threshold: 0.8, // default relation inference confidence
	}

	// Assign Primary Runtime Adapter
	if stack.HasGin {
		cfg.Adapters.Framework = "gin"
	} else if stack.HasChi {
		cfg.Adapters.Framework = "chi"
	} else if stack.HasNestjs {
		cfg.Adapters.Framework = "nestjs"
	} else if stack.HasExpress {
		cfg.Adapters.Framework = "express"
	} else if stack.HasFastapi {
		cfg.Adapters.Framework = "fastapi"
	}

	// Assign Primary Static Parser
	if stack.HasPrisma {
		cfg.Parsers.Database = "prisma"
		cfg.Parsers.Paths = []string{"schema.prisma", "prisma/schema.prisma"}
	} else if stack.HasSqlc {
		cfg.Parsers.Database = "sqlc"
		cfg.Parsers.Paths = []string{"sqlc.yaml"}
	}

	return cfg
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if os.IsNotExist(err) {
		return false
	}
	return !info.IsDir()
}
