package provider

import "github.com/aryanugroho/deskribe/cli/pkg/spec"

// Parser interface for static extraction engines (Prisma, sqlc, Supabase)
type Parser interface {
	Name() string
	ExtractDatabase(paths []string) (*spec.DatabaseSpec, error)
}
