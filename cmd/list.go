package cmd

import (
	"fmt"
	"sort"

	"github.com/spf13/cobra"
	"github.com/TaliaMarine/kalias/internal/config"
)

var listCmd = &cobra.Command{
	Use:   "list [command]",
	Short: "List aliases",
	Args:  cobra.MaximumNArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
        List(args)
	},
}

func List(args []string) {
    cfg := config.GetConfig()

	if len(args) == 0 {
		// List command aliases
		fmt.Println("Command Aliases:")
		if len(cfg.Aliases) == 0 {
			fmt.Println("  (none)")
		} else {
            // Sort for stable output
            keys := make([]string, 0, len(cfg.Aliases))
            for k := range cfg.Aliases {
                keys = append(keys, k)
            }
            sort.Strings(keys)
            
			for _, alias := range keys {
				fmt.Printf("  %s -> %s\n", alias, cfg.Aliases[alias])
			}
		}
	} else {
		// List subcommand aliases for a command
		cmdAlias := args[0]
		canonicalCmd := cfg.ResolveAlias(cmdAlias)
		
		fmt.Printf("Subcommand Aliases for '%s' (alias of '%s' if resolved):\n", cmdAlias, canonicalCmd)
		
        // Check if we have aliases for this command
        found := false
        if cfg.SubcommandAliases != nil {
            if subAliases, ok := cfg.SubcommandAliases[canonicalCmd]; ok && len(subAliases) > 0 {
                found = true
                keys := make([]string, 0, len(subAliases))
                for k := range subAliases {
                    keys = append(keys, k)
                }
                sort.Strings(keys)
                
                for _, alias := range keys {
                    fmt.Printf("  %s -> %s\n", alias, subAliases[alias])
                }
            }
        }
        
        if !found {
            fmt.Println("  (none)")
        }
	}
}
