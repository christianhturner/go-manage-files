# TUI Architecture & Project Structure

## Overview

This document outlines the project structure, and rough outline for "architecture" using Bubble Tea for the go-manage-files TUI application. Bubble Tea is a really solid framework, but wasn't initially intuitive for me, coming from other frameworks. This overview aims to help bridge any gaps.

> **Note:** This project uses Bubble Tea v2, which includes significant API changes from v1. Key differences are documented throughout.

## Bubble Tea v2 Key Changes

### View Method Returns `tea.View`

**v1:**

```go
func (m Model) View() string {
    return "Hello, World!"
}
```

**v2:**

```go
func (m Model) View() tea.View {
    return tea.View{
        Body: "Hello, World!",
    }
}
```

The `tea.View` struct provides additional rendering control and metadata beyond just the string content, and makes the UI framework more inherently declarative.

### Layer-Based Rendering

v2 introduces a layer system for compositing views:

```go
func (m Model) View() tea.View {
    return tea.View{
        Body: mainContent,
        Layers: []tea.Layer{
            {Body: modalContent, X: 10, Y: 5},
        },
    }
}
```

This is particularly useful for modals, overlays, and multi-pane layouts.

### Window Size Handling

Window size messages are now handled more explicitly with `tea.WindowSizeMsg` providing width and height that should be propagated to child components.

## Research and Inspiration

To better understand how other projects are using bubble tea effectively, below are a handful of projects that most inspired this projects approach to organizing the project and patterns you'll likely see throughout. Immense gratitude to the hard work by the developers associated with these projects.

### Projects that inspired this one

1. **Glow** (charmbracelet/glow) - Markdown renderer
   - Structure: Flat with `ui/` directory for TUI components
   - Pattern: Simple, focused components

2. **Superfile** (yorukot/superfile) - File manager
   - Structure: `src/` directory with feature-based organization
   - Pattern: Components organized by feature domain

3. **FM** (mistakenelf/fm) - Terminal file manager
   - Structure: Flat root with feature packages (filetree, statusbar, etc.)
   - Pattern: Each UI component as a separate package

### Common Patterns

- **Flat or shallow hierarchies** - Most projects avoid deep nesting
- **Feature-based organization** - Components grouped by what they do
- **Separation of concerns** - UI, business logic, and utilities separated
- **Model/Update/View per component** - Each component implements Bubble Tea interface

## Project Structure

```
go-manage-files/
├── cmd/                          # CLI commands (Cobra)
├── internal/
│   ├── fileops/                  # File operation business logic
│   ├── components/               # Stand-alone components for CLI
│   ├── config/                   # Configuration management
│   ├── sync/                     # Sync protocol and watchers
│   ├── server/                   # SSH/SFTP server
│   ├── client/                   # SSH client
│   └── tui/                      # TUI application root
│       ├── app.go                # Main application model/update/view
│       ├── canvas.go             # Canvas management and layer rendering
│       ├── messages.go           # Application-level messages
│       ├── components/           # Reusable UI components
│       │   ├── filemanager/      # File manager panel component
│       │   │   ├── model.go      # Panel state and data
│       │   │   ├── update.go     # Event handling
│       │   │   ├── view.go       # Rendering (returns tea.View)
│       │   │   ├── commands.go   # Bubble Tea commands
│       │   │   ├── messages.go   # Component messages
│       │   │   └── panes/        # Nested file panes
│       │   │       ├── model.go
│       │   │       ├── update.go
│       │   │       └── view.go
│       │   ├── modal/            # Modal dialog component
│       │   │   ├── model.go
│       │   │   ├── update.go
│       │   │   ├── view.go       # Returns layer for overlay
│       │   │   └── types.go      # Modal types (info, confirm, input)
│       │   └── statusbar/        # Status bar component
│       │       ├── model.go
│       │       ├── update.go
│       │       └── view.go
│       └── styles/                # Shared styles and themes
│           ├── colors.go
│           ├── borders.go
│           └── layout.go
└── main.go
```

## Architecture Principles

### 1. Application Layer (`internal/tui/`)

The root TUI package manages:

- **Application state** - Top-level model containing all components
- **Event routing** - Distributing messages to appropriate components
- **Layer composition** - Coordinating layout and rendering with v2 layers
- **Global keybindings** - Application-wide keyboard shortcuts

**Files:**

- `app.go` - Main application model implementing `tea.Model`
- `canvas.go` - Layout calculation and layer composition utilities
- `messages.go` - Application-level message types

### 2. Component Layer (`internal/tui/components/`)

Each component is a self-contained Bubble Tea model with:

- **Isolated state** - Component-specific data and configuration
- **Message handling** - Component-specific update logic
- **View rendering** - Component-specific view logic returning `tea.View`
- **Commands** - Async operations returning messages

**Component Structure (v2):**

```go
// model.go - State and initialization
type Model struct {
    width, height int  // Store dimensions for rendering
    // Component state
}

func New() Model { }
func (m Model) Init() tea.Cmd { }

// update.go - Event handling
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
    }
    return m, nil
}

// view.go - Rendering (v2 returns tea.View)
func (m Model) View() tea.View {
    return tea.View{
        Body: m.renderContent(),
    }
}

// commands.go - Async operations
func (m *Model) SomeCommand() tea.Cmd { }

// messages.go - Component messages
type SomeMsg struct { }
```

### 3. Message Flow

```
User Input
    ↓
App.Update() ← WindowSizeMsg, KeyMsg, etc.
    ↓
Route to Component
    ↓
Component.Update() ← Component-specific messages
    ↓
Return Command
    ↓
Execute Async → Generate Message
    ↓
Back to App.Update()
```

### 4. Component Communication

Components communicate through:

1. **Bubble Tea messages** - Type-safe message passing
2. **Parent-child relationships** - Parent manages child state
3. **Shared state** - Via application model when necessary

Example:

```go
// Component emits message
type FileSelectedMsg struct {
    Path string
}

// Parent handles message
case FileSelectedMsg:
    m.modal.Show("File selected: " + msg.Path)
```

## Current Implementation

### File Manager Component (`components/filemanager/`)

Manages multiple file panes with:

- **Multi-pane support** - Split view functionality using layers
- **Focus management** - Track and switch between panes
- **Directory navigation** - Enter/exit directories
- **Size calculation** - Responsive pane sizing with WindowSizeMsg

**Nested Panes** (`components/filemanager/panes/`)

- Individual file list rendering
- File selection and cursor management
- Directory content loading

### Future Components

#### Modal Component (`components/modal/`)

Overlay dialogs using v2 layers for:

- **Info modals** - Display messages to user
- **Confirm modals** - Yes/no confirmations
- **Input modals** - Text input (create file/folder, rename, etc.)
- **Progress modals** - Long-running operations

**Layer-based rendering:**

```go
func (m Modal) View() tea.View {
    return tea.View{
        Layers: []tea.Layer{
            {
                Body: m.renderModal(),
                X:    m.x,
                Y:    m.y,
            },
        },
    }
}
```

#### Status Bar Component (`components/statusbar/`)

Bottom bar displaying:

- Current path
- File count
- Selected items
- Keyboard hints
- System messages

## Design Decisions

### Why `components/` instead of flat structure?

- Clear separation between app logic and UI components
- Easier to locate component-related files
- Scales better as components grow
- Follows React/Vue conventions familiar to many developers

### Why separate `model.go`, `update.go`, `view.go`?

- Follows Elm Architecture principles
- Each file has single responsibility
- Easier to navigate large components
- Clear separation of concerns

### Why `messages.go` per component?

- Messages are part of component's public API
- Easy to discover available messages
- Prevents message type conflicts
- Documents component capabilities

### Why `commands.go` separate from `update.go`?

- Commands are often complex async operations
- Keeps update logic focused on state transitions
- Easier to test commands independently
- Clear distinction between sync and async operations

## File Naming Conventions

- `model.go` - Type definitions, constructors, Init()
- `update.go` - Update() method and state transitions
- `view.go` - View() method returning `tea.View` (v2)
- `commands.go` - Bubble Tea command functions
- `messages.go` - Message type definitions
- `types.go` - Additional type definitions (when needed)
- `styles.go` - Component-specific styles (when needed)

## Best Practices

### 1. Keep Update() Fast

```go
// ❌ Bad - blocking operation
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    data := loadLargeFile() // Blocks event loop
    return m, nil
}

// ✅ Good - async command
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    return m, m.loadFileCmd()
}

func (m *Model) loadFileCmd() tea.Cmd {
    return func() tea.Msg {
        data := loadLargeFile()
        return FileLoadedMsg{data}
    }
}
```

### 2. Store Dimensions for Responsive Rendering (v2)

```go
type Model struct {
    width, height int
}

func (m Model) Update(msg tea.Msg) (Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.WindowSizeMsg:
        m.width = msg.Width
        m.height = msg.Height
    }
    return m, nil
}

func (m Model) View() tea.View {
    // Use m.width and m.height for layout
    return tea.View{
        Body: lipgloss.NewStyle().
            Width(m.width).
            Height(m.height).
            Render(content),
    }
}
```

### 3. Use Pointer Receivers for Updates

```go
// ✅ Modify state in place
func (m *Model) UpdateFocusedPane() {
    m.panes[m.focused].Focused = true
}
```

### 4. Export Only What's Needed

```go
// Public API
type Model struct {
    FilePanes []Pane  // Exported for parent access
    focused   int     // Private implementation detail
}

// Public methods
func (m *Model) GetFocusedPane() *Pane
func (m *Model) NextPane()

// Private helpers
func (m *Model) adjustPaneSize()
```

### 5. Component Initialization

```go
// Provide sensible defaults
func New(path string) Model {
    return Model{
        path:    path,
        focused: true,
        style:   defaultStyle,
    }
}

// Allow configuration
func NewWithOptions(path string, opts Options) Model {
    m := New(path)
    m.showHidden = opts.ShowHidden
    return m
}
```

### 6. Layer-Based Overlays (v2)

```go
// Main view with modal overlay
func (m Model) View() tea.View {
    view := tea.View{
        Body: m.renderMainContent(),
    }

    if m.modalVisible {
        view.Layers = []tea.Layer{
            {
                Body: m.modal.View().Body,
                X:    (m.width - modalWidth) / 2,
                Y:    (m.height - modalHeight) / 2,
            },
        }
    }

    return view
}
```

## Testing Strategy

Bubble tea provides a testing framework which is detailed here in their [blog post](https://charm.land/blog/teatest/), and a good example of implementing tests for a component can be found [here](https://leg100.github.io/en/posts/building-bubbletea-programs/#9-use-teatest-for-end-to-end-tests).

### Unit Tests

- Test state transitions in `update.go`
- Test command functions return correct messages
- Test view rendering with different states
- Test WindowSizeMsg handling

### Integration Tests

- Test component message flow
- Test parent-child communication
- Test keyboard navigation
- Test layer composition

## Bubble Tea v2 Migration Notes

If migrating from v1 to v2:

1. **Update View signatures:**

   ```go
   // v1
   func (m Model) View() string

   // v2
   func (m Model) View() tea.View
   ```

2. **Store dimensions in model:**

   ```go
   type Model struct {
       width, height int
   }
   ```

3. **Handle WindowSizeMsg:**

   ```go
   case tea.WindowSizeMsg:
       m.width = msg.Width
       m.height = msg.Height
   ```

4. **Use layers for overlays:**

   ```go
   return tea.View{
       Body: mainContent,
       Layers: []tea.Layer{
           {Body: overlay, X: x, Y: y},
       },
   }
   ```

## References

- [Bubble Tea v2 Documentation](https://github.com/charmbracelet/bubbletea)
- [Bubble Tea v2 Migration Guide](https://github.com/charmbracelet/bubbletea/discussions/1374)
- [Building Bubble Tea Programs](http://leg100.github.io/en/posts/building-bubbletea-programs/)
- [The Elm Architecture](https://guide.elm-lang.org/architecture/)
- [Go Project Layout](https://github.com/golang-standards/project-layout)

## Conclusion

This architecture balances:

- **Simplicity** - Flat where possible, nested where beneficial
- **Scalability** - Easy to add new components
- **Maintainability** - Clear organization and conventions
- **Idiomaticity** - Follows Go and Bubble Tea v2 best practices

The structure supports both current needs and future growth while remaining approachable for contributors familiar with Bubble Tea patterns. The v2 layer system provides powerful composition capabilities for complex UIs like modals and multi-pane layouts.
