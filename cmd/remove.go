package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/TaliaMarine/kalias/internal/config"
)

var removeCmd = &cobra.Command{
	Use:   "remove [alias] [command]",
	Short: "Remove an alias",
	Args:  cobra.RangeArgs(1, 2),
	Run: func(cmd *cobra.Command, args []string) {
        Remove(args)
	},
}

func Remove(args []string) {
    cfg := config.GetConfig()
    
    if len(args) == 1 {
        // k remove <alias>
        alias := args[0]
        if cfg.RemoveAlias(alias) {
            fmt.Printf("Removed alias '%s'\n", alias)
        } else {
             fmt.Printf("Alias '%s' not found\n", alias)
             return
        }
    } else if len(args) == 2 {
        // k remove <alias> <context>
        // Mirroring add: "k add p get pod". Remove: "k remove p get" ?
        // Spec says: "remove does the opposite of add by removing aliases"
        // Since add is "alias context target" or "alias target", and here we are removing alias.
        // If we want to remove alias `p` from `get`, we need to know `p` and `get`.
        // So `k remove p get`.
        
        alias := args[0]
        context := args[1]
        
        // Resolve context if it is an alias? 
        // add command: k add p g pod (context g -> get).
        // So yes, resolve context.
        canonicalContext := cfg.ResolveAlias(context)
        
        if cfg.RemoveSubcommandAlias(canonicalContext, alias) {
             fmt.Printf("Removed alias '%s' from command '%s'\n", alias, canonicalContext)
        } else {
             fmt.Printf("Alias '%s' not found for command '%s'\n", alias, canonicalContext)
             return
        }
    }
    
    if err := config.SaveConfig(); err != nil {
        fmt.Printf("Error saving config: %v\n", err)
    }
}
