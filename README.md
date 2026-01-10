# kalias - Kubectl-Aliaser

[![Go Report Card](https://goreportcard.com/badge/github.com/TaliaMarine/kalias)](https://goreportcard.com/report/github.com/TaliaMarine/kalias)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

`kalias` is a powerful CLI wrapper for `kubectl` that enables you to create and manage aliases for commands and subcommands. It simplifies your Kubernetes workflow by allowing you to define short, memorable shortcuts for complex command structures while maintaining full compatibility with standard `kubectl` arguments and flags.

## Features

*   **Command Aliasing**: Create short aliases for primary commands (e.g., `g` for `get`).
*   **Subcommand Aliasing**: Context-aware aliases for subcommands (e.g., `p` for `pod` only under `get`).
*   **Seamless Passthrough**: Any command or argument not intercepted as an alias is forwarded directly to `kubectl`.
*   **Recursive Resolution**: Aliases can be used when defining other aliases.
*   **Configuration Management**: aliases are persisted in `~/.config/kalias.json`.
*   **Zero Overhead**: Minimal latency added to your kubectl calls.

## Installation

### Using Go

If you have Go installed (1.25+), you can install `kalias` directly:

```bash
go install github.com/TaliaMarine/kalias@latest
mv $(go env GOPATH)/bin/kalias $(go env GOPATH)/bin/k
```
*Note: We recommend renaming the binary to `k` for maximum efficiency, which is the convention used in this documentation.*

### From Source

```bash
git clone https://github.com/TaliaMarine/kalias.git
cd kalias
go build -o k .
sudo mv k /usr/local/bin/
```

### Pre-built Binaries

Check the [Releases](https://github.com/TaliaMarine/kalias/releases) page for pre-built binaries for your operating system.

## Usage

### Managing Aliases

`kalias` (or `k`) comes with built-in commands to manage your configuration: `add`, `remove`, and `list`.

#### Adding Aliases

**Alias a Command**
Map `g` to `kubectl get`:
```bash
k add g get
```

**Alias a Subcommand**
Map `p` to `pod` only when used with `get` (or its alias `g`):
```bash
# syntax: k add <sub-alias> <parent-command> <target>
k add p get pod
# OR if 'g' is already aliased to 'get'
k add p g pod
```

#### Listing Aliases

List all top-level command aliases:
```bash
k list
```

List subcommand aliases for a specific command:
```bash
k list get
# or
k list g
```

#### Removing Aliases

Remove a command alias:
```bash
k remove g
```

Remove a subcommand alias:
```bash
k remove p get
```

### Running Commands

Once configured, use `k` just like valid `kubectl`, but with your superpowers enabled.

**Get Pods**
```bash
# Standard
k get pods

# With Aliases (if configured)
k g p
```

**With Flags**
Flags are passed through seamlessly.
```bash
k g p -n my-namespace -o yaml
```

**Mix and Match**
You can mix aliases with standard commands.
```bash
k g pods
k get p
```

## Configuration

Aliases are stored in a JSON file located at `~/.config/kalias.json`. You can manually edit this file if preferred, though using the CLI commands is recommended.

**Example Configuration:**
```json
{
  "aliases": {
    "d": "describe",
    "g": "get",
    "rm": "delete"
  },
  "subcommandAliases": {
    "describe": {
      "p": "pod"
    },
    "get": {
      "p": "pod",
      "s": "service"
    }
  }
}
```

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1.  Fork the repository
2.  Create your feature branch (`git checkout -b feature/amazing-feature`)
3.  Commit your changes (`git commit -m 'Add some amazing feature'`)
4.  Push to the branch (`git push origin feature/amazing-feature`)
5.  Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
