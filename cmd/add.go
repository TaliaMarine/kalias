package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/TaliaMarine/kalias/internal/config"
)

var addCmd = &cobra.Command{
	Use:   "add [alias] [command] [subcommand]",
	Short: "Add a new alias",
	Args:  cobra.RangeArgs(2, 3),
	Run: func(cmd *cobra.Command, args []string) {
        Add(args)
	},
}

func Add(args []string) {
    cfg := config.GetConfig()
    
    if len(args) == 2 {
        // k add <alias> <target>
        alias := args[0]
        target := args[1]
        cfg.AddAlias(alias, target)
        fmt.Printf("Added alias '%s' -> '%s'\n", alias, target)
    } else if len(args) == 3 {
        // k add <alias> <context> <target>
        alias := args[0]
        context := args[1]
        target := args[2] 
        
        // Resolve context if it is an alias
        canonicalContext := cfg.ResolveAlias(context)
        
        cfg.AddSubcommandAlias(canonicalContext, alias, target)
        fmt.Printf("Added alias '%s' -> '%s' for command '%s'\n", alias, target, canonicalContext)
    }
    
    if err := config.SaveConfig(); err != nil {
        fmt.Printf("Error saving config: %v\n", err)
    }
}

func init() {
    // We don't attach to RootCmd here because RootCmd uses Manual Dispatch or DisableFlagParsing.
    // We will handle execution in root.go manually. 
    // Although adding it to RootCmd doesn't hurt if we don't execute RootCmd.Execute() the traditional way,
    // but RootCmd.Execute() is what main calls.
    // If DisableFlagParsing is true, RootCmd.Run is called for "add".
    // So we don't need to add it to RootCmd. Or we can, but it won't be dispatched automatically.
	// RootCmd.AddCommand(addCmd)
}
