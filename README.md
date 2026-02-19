# GoManageFiles (mngfiles)

## Rsources

<https://medium.com/@yashbatra11111/10-golang-tricks-that-made-me-a-10x-developer-ee4cd358048b>

leg100.github.io/en/posts/building-bubbletea-programs/

A command-line and TUI file manager written in Go with support for local file operations, SSH/SFTP server, and workspace management.

## Features

### File Operations

- **List**: Browse directories with formatted output
- **Copy/Move**: Copy or move files and directories (recursive)
- **Delete**: Remove files and directories
- **Rename**: Rename files and directories
- **Search**: Find files by pattern (case-insensitive)
- **Permissions**: Change file permissions (chmod)
- **Compression**: Create and extract tar.gz archives
- **Batch Operations**: Perform operations on multiple files at once

### Workspace Management

- Configure workspaces with local and remote paths
- Gitignore-style ignore patterns
- Store workspace configurations in `~/.mngfiles/config.yaml`

### SSH/SFTP Server

- Built-in SSH server with SFTP support
- Host key generation and management
- Serve directories over SSH/SFTP

### File Watching

- Monitor directories for changes
- Support for ignore patterns
- Debouncing to avoid duplicate events

### TUI (Terminal User Interface)

- Interactive file browser
- Keyboard navigation
- Built with Bubble Tea

## Installation

```bash
go build -o mngfiles
```

## Usage

### File Operations

```bash
# List directory
mngfiles ls /path/to/dir

# Copy files
mngfiles cp source.txt destination.txt

# Move files
mngfiles mv old.txt new.txt

# Delete files
mngfiles rm file.txt

# Rename files
mngfiles rename old.txt new.txt

# Search for files
mngfiles search /path/to/dir pattern

# Change permissions
mngfiles chmod 0644 file.txt

# Compress directory
mngfiles compress create /path/to/dir archive.tar.gz

# Extract archive
mngfiles compress extract archive.tar.gz /path/to/dest

# Batch operations
mngfiles batch copy file1.txt file2.txt --dest /destination
mngfiles batch move file1.txt file2.txt --dest /destination
mngfiles batch delete file1.txt file2.txt file3.txt
```

### Workspace Management

```bash
# Initialize configuration
mngfiles init

# Add workspace
mngfiles workspace add myproject /local/path user@host:/remote/path --ignore "*.log,node_modules"

# List workspaces
mngfiles workspace list

# Remove workspace
mngfiles workspace remove myproject
```

### SSH/SFTP Server

```bash
# Start server on default port (2222)
mngfiles serve /path/to/directory

# Start server on custom port
mngfiles serve /path/to/directory --port 3000

# Specify custom host key
mngfiles serve /path/to/directory --key /path/to/key
```

### TUI

```bash
# Launch TUI file browser
mngfiles tui

# Browse specific directory
mngfiles tui /path/to/dir
```

## Configuration

Configuration is stored in `~/.mngfiles/config.yaml`:

```yaml
workspaces:
  - name: myproject
    localpath: /local/path
    remotepath: /remote/path
    remotehost: user@example.com
    ignorepatterns:
      - "*.log"
      - "node_modules"
      - ".git"
```

## Architecture

```
go-manage-files/
├── cmd/                    # Cobra CLI commands
├── internal/
│   ├── fileops/           # File operations
│   ├── config/            # Configuration management
│   ├── sync/
│   │   ├── protocol/      # Sync protocol
│   │   └── watcher/       # File watching
│   ├── server/            # SSH/SFTP server
│   ├── client/            # SSH client
│   └── tui/               # Terminal UI
└── main.go
```

## Testing

```bash
# Run all tests
go test ./internal/... -v

# Run specific package tests
go test ./internal/fileops/... -v
go test ./internal/config/... -v
go test ./internal/server/... -v
go test ./internal/sync/watcher/... -v
```

## Dependencies

- **Cobra**: CLI framework
- **Viper**: Configuration management
- **Bubble Tea**: TUI framework
- **fsnotify**: File system notifications
- **gliderlabs/ssh**: SSH server
- **pkg/sftp**: SFTP implementation
- **golang.org/x/crypto/ssh**: SSH client

## Development Status

### Completed

- ✅ Full CLI file operations
- ✅ Configuration management with workspaces
- ✅ File watching with ignore patterns
- ✅ SSH/SFTP server
- ✅ Basic TUI file browser
- ✅ Sync protocol foundation
- ✅ 30+ unit tests

### Future Enhancements

- Full bidirectional sync implementation
- Delta encoding for efficient file transfer
- Conflict resolution with versioning
- Advanced TUI features (dual-pane, dashboard)
- Context-aware launch
- Client sync commands

## License

MIT
