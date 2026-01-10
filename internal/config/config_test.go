package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestResolveAlias(t *testing.T) {
	c := &Config{
		Aliases: map[string]string{
			"g": "get",
			"d": "describe",
		},
	}

	assert.Equal(t, "get", c.ResolveAlias("g"))
	assert.Equal(t, "describe", c.ResolveAlias("d"))
	assert.Equal(t, "delete", c.ResolveAlias("delete")) // Not aliased
}

func TestResolveSubcommandAlias(t *testing.T) {
	c := &Config{
		SubcommandAliases: map[string]map[string]string{
			"get": {
				"p": "pod",
			},
		},
	}

	val, ok := c.GetSubcommandAlias("get", "p")
	assert.True(t, ok)
	assert.Equal(t, "pod", val)

	val, ok = c.GetSubcommandAlias("get", "x")
	assert.False(t, ok)
	assert.Equal(t, "", val)

	val, ok = c.GetSubcommandAlias("describe", "p")
	assert.False(t, ok)
	assert.Equal(t, "", val)
}

func TestHasSubcommandAliases(t *testing.T) {
    c := &Config{
		SubcommandAliases: map[string]map[string]string{
			"get": {
				"p": "pod",
			},
		},
	}
    
    assert.True(t, c.HasSubcommandAliases("get"))
    assert.False(t, c.HasSubcommandAliases("describe"))
}
