package provider

import "github.com/aryanugroho/deskribe/cli/pkg/spec"

// Adapter interface for runtime frameworks (Gin, Chi, Express logic runner)
type Adapter interface {
	Name() string
	ExtractAPI() (*spec.APISpec, error)
	RunScanMode() error
}
