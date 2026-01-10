package store

import (
	"os"

	"github.com/BurntSushi/toml"
)

// DefaultPatterns are the built-in file patterns to discover
var DefaultPatterns = []string{
	"AGENTS.md",
	"CLAUDE.md",
	".claude",
	".cursor",
	".github/copilot-instructions.md",
	".windsurfrules",
	".aider*",
}

// Config represents the korok configuration
type Config struct {
	Patterns PatternConfig `toml:"patterns"`
}

// PatternConfig holds pattern customization
type PatternConfig struct {
	Extra   []string `toml:"extra"`
	Exclude []string `toml:"exclude"`
}

// LoadConfig loads config from the store, or returns defaults
func (s *Store) LoadConfig() (*Config, error) {
	cfg := &Config{}

	data, err := os.ReadFile(s.ConfigPath())
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil // Return empty config, use defaults
		}
		return nil, err
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, err
	}

	return cfg, nil
}

// EffectivePatterns returns the patterns to use for discovery
func (c *Config) EffectivePatterns() []string {
	// Start with defaults
	patterns := make([]string, 0, len(DefaultPatterns)+len(c.Patterns.Extra))

	// Add defaults, excluding any in exclude list
	excludeSet := make(map[string]bool)
	for _, e := range c.Patterns.Exclude {
		excludeSet[e] = true
	}

	for _, p := range DefaultPatterns {
		if !excludeSet[p] {
			patterns = append(patterns, p)
		}
	}

	// Add extra patterns
	patterns = append(patterns, c.Patterns.Extra...)

	return patterns
}
