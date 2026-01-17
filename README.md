# gomon

[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)](https://golang.org)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**gomon** is a lightweight, powerful file watcher and auto-reload tool for Go development. It monitors your Go source files and automatically rebuilds, tests, formats, or runs custom commands when changes are detected - just like nodemon for Node.js.

## ✨ Features

- 🔄 **Auto-rebuild** - Automatically rebuild your Go packages on file changes
- 🎨 **Auto-format** - Format your code with `go fmt` on save
- ✅ **Auto-test** - Run tests automatically when files change
- 📦 **Auto-install** - Install packages automatically
- ⚡ **Custom commands** - Run any command or script
- 📋 **Command queue** - Execute multiple commands in sequence
- ⚙️ **Config file support** - JSON and YAML configuration files
- 🔁 **Manual restart** - Type `rs` to manually trigger restart
- 🎯 **Smart debouncing** - Avoid restart spam on rapid file changes
- 🌈 **Colored output** - Beautiful, readable terminal output
- 🚀 **Fast & lightweight** - Minimal resource usage
- 🛡️ **Graceful shutdown** - Clean process termination

## 📦 Installation

```bash
go install github.com/onoja123/gomon@latest
```

Or build from source:

```bash
git clone https://github.com/onoja123/gomon.git
cd gomon
go build -o gomon
go install
```

## 🚀 Quick Start

```bash
# Watch current directory and build automatically
gomon

# Watch and format automatically
gomon -f

# Watch and run tests
gomon -t

# Watch and run custom command
gomon -- go run main.go

# Watch specific directory
gomon path/to/package
```

## 📖 Usage

### Basic Commands

```bash
gomon [flags] [dir] -- [command]
```

### Flags

| Flag | Short | Description |
|------|-------|-------------|
| `-f` | | Format Go files on change |
| `-b` | | Build package on change |
| `-t` | | Test package on change |
| `-i` | | Install package on change |
| `-x` | | Verbose output |
| `-c` | `-config` | Path to config file |
| `--no-colors` | | Disable colored output |

### Examples

#### Basic Monitoring

```bash
# Watch current directory and build (default behavior)
gomon

# Watch specific directory
gomon ./cmd/api

# Watch and format
gomon -f

# Watch and build
gomon -b
```

#### Multiple Operations

```bash
# Format and build
gomon -f -b

# Format, build, and test
gomon -f -b -t

# All operations: format, build, test, install
gomon -f -b -t -i
```

#### Custom Commands

```bash
# Run a Go file
gomon -- go run main.go

# Run with arguments
gomon -- go run cmd/server/main.go -port 8080

# Run from specific directory
gomon src -- go run server.go

# Execute custom script
gomon -- ./scripts/dev.sh
```

#### Verbose Mode

```bash
# See detailed output
gomon -b -x

# Watch specific directory with verbose
gomon -b -x path/to/package
```

#### Manual Restart

While gomon is running, type `rs` and press Enter to manually trigger a restart:

```bash
$ gomon -b
[gomon] Starting gomon...
[gomon] Watching: .
rs  # Type this and press Enter
[gomon] Manually restarting...
[gomon] Building...
```

## ⚙️ Configuration Files

gomon supports configuration files in JSON or YAML format. It automatically looks for these files in the current directory:

- `.gomonrc`
- `.gomonrc.json`
- `.gomonrc.yaml`
- `.gomonrc.yml`

Or specify a custom config file:

```bash
gomon -c path/to/config.json
```

### JSON Configuration

```json
{
  "watch_dir": ".",
  "extensions": [".go", ".mod", ".sum"],
  "ignore": [".git", "vendor", "tmp", "*.test"],
  "format": true,
  "build": true,
  "test": false,
  "install": false,
  "delay": 1000000000,
  "verbose": false,
  "no_colors": false,
  "command": ["go", "run", "main.go"],
  "queue": [
    {
      "name": "Generate code",
      "command": ["go", "generate", "./..."]
    },
    {
      "name": "Run linter",
      "command": ["golangci-lint", "run"]
    }
  ]
}
```

### YAML Configuration

```yaml
# .gomonrc.yaml
watch_dir: .
extensions:
  - .go
  - .mod
  - .sum
ignore:
  - .git
  - vendor
  - tmp
  - "*.test"
format: true
build: true
test: false
install: false
delay: 1s
verbose: false
no_colors: false

# Optional: Run custom command
command:
  - go
  - run
  - main.go

# Optional: Command queue
queue:
  - name: Generate code
    command: [go, generate, ./...]
  - name: Run linter
    command: [golangci-lint, run, --fast]
  - name: Build swagger docs
    command: [swag, init, -g, cmd/api/main.go]
```

### Configuration Options

| Option | Type | Default | Description |
|--------|------|---------|-------------|
| `watch_dir` | string | `.` | Directory to watch |
| `extensions` | array | `[".go"]` | File extensions to monitor |
| `ignore` | array | `[".git", "vendor", ...]` | Patterns to ignore |
| `format` | boolean | `false` | Auto-format on change |
| `build` | boolean | `false` | Auto-build on change |
| `test` | boolean | `false` | Auto-test on change |
| `install` | boolean | `false` | Auto-install on change |
| `delay` | duration | `1s` | Delay before restart (nanoseconds in JSON, duration string in YAML) |
| `verbose` | boolean | `false` | Enable verbose output |
| `no_colors` | boolean | `false` | Disable colored output |
| `command` | array | `[]` | Custom command to run |
| `queue` | array | `[]` | Sequential command queue |

## 🎯 Advanced Usage

### Command Queue

Execute multiple commands in sequence before running your main command:

```yaml
# .gomonrc.yaml
watch_dir: ./cmd/api
format: true
build: true

queue:
  # 1. Generate mocks
  - name: Generate Mocks
    command: [mockgen, -source=internal/service.go, -destination=mocks/service.go]
  
  # 2. Run code generation
  - name: Generate Code
    command: [go, generate, ./...]
  
  # 3. Lint code
  - name: Lint
    command: [golangci-lint, run, --fast]
  
  # 4. Generate API docs
  - name: Swagger
    command: [swag, init, -g, cmd/api/main.go]

# After queue completes, format and build
```

### Complex Workflow Example

```yaml
# Development workflow with database migrations
watch_dir: ./cmd/server
extensions: [.go, .sql]
ignore: [.git, vendor, tmp, "*.test", migrations/backup]
verbose: true
delay: 2s

queue:
  # Run database migrations
  - name: Migrate DB
    command: [migrate, -path, ./migrations, -database, "postgres://localhost/dev", up]
  
  # Generate SQL models
  - name: Generate Models
    command: [sqlc, generate]
  
  # Format code
  - name: Format
    command: [go, fmt, ./...]
  
  # Lint
  - name: Lint
    command: [golangci-lint, run]
  
  # Run tests
  - name: Test
    command: [go, test, -v, ./...]

# Finally run the server
command: [go, run, cmd/server/main.go, -env, development]
```

### Integration with Other Tools

```yaml
# Example: Tailwind CSS + Air + Go
watch_dir: .
extensions: [.go, .html, .css]

queue:
  # Rebuild Tailwind CSS
  - name: Build CSS
    command: [npx, tailwindcss, -i, ./static/input.css, -o, ./static/output.css]
  
  # Templ generation
  - name: Generate Templ
    command: [templ, generate]
  
  # Format
  - name: Format
    command: [go, fmt, ./...]

# Run the server
command: [go, run, ., -port, "3000"]
```

## 🎨 Output Examples

```bash
$ gomon -f -b -t

[gomon] Starting gomon...
[gomon] Watching: .
[gomon] Formatting...
[gomon] Building...
[gomon] Testing...
[gomon] All tests passed

# After file change
[gomon] File changed: internal/handler.go
[gomon] Restarting due to changes...
[gomon] Formatting...
[gomon] Building...
[gomon] Testing...
[gomon] All tests passed
```

## 🔧 Development

### Project Structure

```
gomon/
├── main.go                    # Entry point
├── internal/
│   ├── cli/
│   │   └── parser.go         # CLI argument parsing
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── monitor/
│   │   └── monitor.go        # File watching logic
│   ├── runner/
│   │   └── runner.go         # Command execution
│   └── logger/
│       └── logger.go         # Colored logging
├── go.mod
├── go.sum
└── README.md
```

### Building from Source

```bash
# Clone repository
git clone https://github.com/onoja123/gomon.git
cd gomon

# Install dependencies
go mod download

# Build
go build -o gomon

# Run tests
go test ./...

# Install
go install
```

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

1. Fork the repository
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- Inspired by [nodemon](https://nodemon.io/) for Node.js
- Built with [fsnotify](https://github.com/fsnotify/fsnotify) for cross-platform file system notifications

## 📮 Support

- 🐛 [Report a bug](https://github.com/onoja123/gomon/issues)
- 💡 [Request a feature](https://github.com/onoja123/gomon/issues)
- 📖 [Documentation](https://github.com/onoja123/gomon)

## 🌟 Show your support

Give a ⭐️ if this project helped you!

---

Made with ❤️ by [onoja123](https://github.com/onoja123)