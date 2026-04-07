package config

// DeskribeConfig defines the shape of deskribe.config.json
type DeskribeConfig struct {
	Service   string       `mapstructure:"service" json:"service"`
	Monorepo  bool         `mapstructure:"monorepo" json:"monorepo"`
	Adapters  AdapterConfig `mapstructure:"adapters" json:"adapters"`
	Parsers   ParserConfig  `mapstructure:"parsers" json:"parsers"`
	Threshold float64      `mapstructure:"confidence_threshold" json:"confidence_threshold"`
	Cloud     CloudConfig  `mapstructure:"cloud" json:"cloud"`
}

type AdapterConfig struct {
	Framework string   `mapstructure:"framework" json:"framework"`
	ScanMode  bool     `mapstructure:"scan_mode" json:"scan_mode"`
	Exclude   []string `mapstructure:"exclude" json:"exclude"`
}

type ParserConfig struct {
	Database string   `mapstructure:"database" json:"database"`
	Paths    []string `mapstructure:"paths" json:"paths"`
}

type CloudConfig struct {
	Target string `mapstructure:"target" json:"target"` // URL to push to
	Wait   bool   `mapstructure:"wait" json:"wait"`     // synchronous wait
}
