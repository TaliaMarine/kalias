package cmd

import (
	"fmt"
	"os"
	"os/exec"

	"github.com/spf13/cobra"
	"github.com/TaliaMarine/kalias/internal/config"
)

var RootCmd = &cobra.Command{
	Use:                "k",
	Short:              "Kubectl Aliaser",
	DisableFlagParsing: true,
	Run: func(cmd *cobra.Command, args []string) {
        // Handle help manually just in case
        if len(args) == 1 && (args[0] == "--help" || args[0] == "-h") {
            cmd.Help()
            return
        }

        // Manual Dispatch for internal commands
        if len(args) > 0 {
            switch args[0] {
            case "add":
                // Validate args manually as we bypassed Cobra's validation
                if len(args) < 3 || len(args) > 4 { // "add" + 2 or 3 args
                    fmt.Println("Usage: k add [alias] [command] [subcommand]")
                    os.Exit(1)
                }
                Add(args[1:])
                return
            case "remove":
                if len(args) < 2 || len(args) > 3 { // "remove" + 1 or 2 args
                     fmt.Println("Usage: k remove [alias] [command]")
                     os.Exit(1)
                }
                Remove(args[1:])
                return
            case "list":
                 if len(args) > 2 { // "list" + 0 or 1 arg
                     fmt.Println("Usage: k list [command]")
                     os.Exit(1)
                 }
                 List(args[1:])
                 return
            }
        }

		cfg := config.GetConfig()
	
		// Using args directly from Cobra (which are essentially os.Args[1:] when DisableFlagParsing is true)
        // But let's verify if Cobra trips over anything.
        // If DisableFlagParsing is true, args argument contains everything.
        
        finalArgs := []string{}
        var currentCommand string
        commandFound := false
        subcommandFound := false
        
        for _, arg := range args {
            if !commandFound {
                // Heuristic: skip flags (starting with -) for alias checking
                // This prevents -n (if user aliased 'n'?) issues, but maybe we want to allow aliasing flags?
                // Spec doesn't forbid it. But safest is to process everything.
                
                // Check if this arg is an alias
                resolved := cfg.ResolveAlias(arg)
                if resolved != arg {
                    finalArgs = append(finalArgs, resolved)
                    currentCommand = resolved
                    commandFound = true
                    continue
                }
                
                // Check if it is a command that has sub-aliases
                if cfg.HasSubcommandAliases(arg) {
                     currentCommand = arg
                     commandFound = true
                }
                 
                finalArgs = append(finalArgs, arg)
            } else if !subcommandFound {
                // If it looks like a flag, ignore (flags usually follow command, but can be interspersed in kubectl?)
                // kubectl get -n foo pod -> arg 'pod' is subcommand.
                // If we see -n, we skip.
                if len(arg) > 0 && arg[0] == '-' {
                    finalArgs = append(finalArgs, arg)
                    continue
                }

                // We have a command, looking for subcommand alias
                resolved, ok := cfg.GetSubcommandAlias(currentCommand, arg)
                if ok {
                    finalArgs = append(finalArgs, resolved)
                    subcommandFound = true 
                } else {
                    finalArgs = append(finalArgs, arg)
                }
            } else {
                finalArgs = append(finalArgs, arg)
            }
        }
        
        // Pass through to kubectl
        cmdExec := exec.Command("kubectl", finalArgs...)
        cmdExec.Stdin = os.Stdin
        cmdExec.Stdout = os.Stdout
        cmdExec.Stderr = os.Stderr
        
        if err := cmdExec.Run(); err != nil {
            if exitErr, ok := err.(*exec.ExitError); ok {
                os.Exit(exitErr.ExitCode())
            }
            // If kubectl not found or other error
            fmt.Fprintf(os.Stderr, "Error: %v\n", err)
            os.Exit(1)
        }
	},
}

func Execute() {
	if err := RootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(func() {
        if err := config.LoadConfig(); err != nil {
            // Warn but proceed? Or fail?
            // If config doesn't exist, LoadConfig handles it (creates default).
            // Error here means FS error.
            fmt.Fprintf(os.Stderr, "Warning: failed to load config: %v\n", err)
        }
    })
}
