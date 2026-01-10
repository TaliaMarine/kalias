package config

import (
	"encoding/json"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type Config struct {
	Aliases           map[string]string            `json:"aliases" mapstructure:"aliases"`
	SubcommandAliases map[string]map[string]string `json:"subcommandAliases" mapstructure:"subcommandAliases"`
}

var currentConfig *Config

func LoadConfig() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configPath := filepath.Join(home, ".config")
	configName := "kalias"
	configType := "json"

	viper.AddConfigPath(configPath)
	viper.SetConfigName(configName)
	viper.SetConfigType(configType)

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			// Config file not found; ignore error if desired or create default
			currentConfig = &Config{
				Aliases:           make(map[string]string),
				SubcommandAliases: make(map[string]map[string]string),
			}
			return nil
		}
		return err
	}

	currentConfig = &Config{
		Aliases:           make(map[string]string),
		SubcommandAliases: make(map[string]map[string]string),
	}
	return viper.Unmarshal(currentConfig)
}

func GetConfig() *Config {
    if currentConfig == nil {
        currentConfig = &Config{
            Aliases:           make(map[string]string),
            SubcommandAliases: make(map[string]map[string]string),
        }
    }
	return currentConfig
}

func SaveConfig() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}

	configPath := filepath.Join(home, ".config", "kalias.json")
	
	// Ensure directory exists
	configDir := filepath.Dir(configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return err
	}

	// Viper's WriteConfigAs has some quirks, and we want to ensure we write exactly our struct structure.
	// We can update viper's internal state and write, or just dump JSON.
	// Dumping JSON is safer to ensure schema match.
	
	data, err := json.MarshalIndent(currentConfig, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(configPath, data, 0644)
}

func (c *Config) AddAlias(alias, target string) {
	if c.Aliases == nil {
		c.Aliases = make(map[string]string)
	}
	c.Aliases[alias] = target
}

func (c *Config) RemoveAlias(alias string) bool {
    if c.Aliases == nil {
        return false
    }
    if _, ok := c.Aliases[alias]; ok {
        delete(c.Aliases, alias)
        return true
    }
    return false
}

func (c *Config) AddSubcommandAlias(parent, alias, target string) {
    if c.SubcommandAliases == nil {
        c.SubcommandAliases = make(map[string]map[string]string)
    }
	if c.SubcommandAliases[parent] == nil {
		c.SubcommandAliases[parent] = make(map[string]string)
	}
	c.SubcommandAliases[parent][alias] = target
}

func (c *Config) RemoveSubcommandAlias(parent, alias string) bool {
    if c.SubcommandAliases == nil {
        return false
    }
    if subMap, ok := c.SubcommandAliases[parent]; ok {
        if _, ok := subMap[alias]; ok {
            delete(subMap, alias)
            // Clean up parent if empty? Spec doesn't say, but good practice.
            if len(subMap) == 0 {
                delete(c.SubcommandAliases, parent)
            }
            return true
        }
    }
    return false
}

func (c *Config) GetAlias(alias string) (string, bool) {
	val, ok := c.Aliases[alias]
	return val, ok
}

func (c *Config) GetSubcommandAlias(parent, alias string) (string, bool) {
	if c.SubcommandAliases == nil {
		return "", false
	}
	if subMap, ok := c.SubcommandAliases[parent]; ok {
		val, ok := subMap[alias]
		return val, ok
	}
	return "", false
}

func (c *Config) ResolveAlias(alias string) string {
	if val, ok := c.Aliases[alias]; ok {
		return val
	}
	return alias
}

func (c *Config) HasSubcommandAliases(cmd string) bool {
    if c.SubcommandAliases == nil {
        return false
    }
    _, ok := c.SubcommandAliases[cmd]
    return ok
}
