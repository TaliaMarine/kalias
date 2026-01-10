# kalias - Kubectl-Aliaser

An application that calls `kubectl` with the given arguments but allows substituting and managing aliases for commands and subcommands as described in the usages section

# Technical

- Saves aliases to ~/.config/kalias.json
- binary file for kalias app will be `k` below

## General instructions

- CLI tool named gh-shell
- Implemented in Go (latest stable version, 1.25+)
- The codebase follows Go's best practices and idioms.
- It uses Go modules for dependency management.
- The project is structured in a way that promotes modularity and maintainability.
- It includes comprehensive error handling and logging mechanisms (optional json logs).
- Unit tests and integration tests are written using Go's testing package.
- Viper library is used for configuration management.
- GitHub location is https://github.com/TaliaMarine/kalias

# Usages

## usages for aliasing commands

- add alias `g` for `get` command
```
k add g get
```

- add alias 'd' for 'describe' command
```
k add d describe
```

- add alias 'rm' for 'delete' command
```
k add rm delete
```

## usage for aliasing subcommands

- add alias `p` for `pod` subcommand of `get`
```
k add p get pod
k add p g pod (if there is a 'g' alias for 'get' already)
```

- add alias `p` for `pod` subcommand of `describe`
```
k add p describe pod
k add p d pod (if there is an alias named d for describe already)
```

## usage using the aliases by intercepting and translating

with aliases created/defined above

- get pod/s
```
k g p
k g p my-pod
k g p -n myns my-pod
```

but also works with regular arguments (not aliases)

```
k get pods
k g pod my-pod
```

- describe pod

```
k d pod my-pod
k d p my-pod
k d p -n myns mypod
```

- delete

```
k rm pod mypod
```

# Workings

- k is followed by a command and a subcommand
- if the command (is not an alias) is not known, it's forwarded to kubectl for all arugments
- if the command is known and the subcommand (is not an alias) is not known, the command alias is translated and the rest of the arguments are provided to kubectl as is
- if the command and the subcommand are known then they are translated to the real command/subcommands to be provided to kubectl along with the rest of the arguments as is
- followed by the command "add" is to be intercepted and fully handled in the app, it's to add the aliases
- additionally "remove" does the opposite of add by removing aliases 
- also "list" lists the aliases for commands, and subcommands if a command alias is provided