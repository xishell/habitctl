# habitctl

Manage your habits like services. A terminal-based habit tracker with a clean, minimalist interface.

## Features

- Simple, keyboard-driven interface
- Track daily habits with checkbox toggles
- Minimal dependencies
- Built with Bubble Tea TUI framework

## Installation

### From Source

```bash
git clone https://github.com/xishell/habitctl.git
cd habitctl
go build
```

### Using Go Install

```bash
go install github.com/xishell/habitctl@latest
```

## Usage

Run the application:

```bash
./habitctl
```

### Keyboard Controls

- `↑/k` - Move cursor up
- `↓/j` - Move cursor down
- `space` - Toggle habit completion
- `q` or `ctrl+c` - Quit

## Project Structure

```
habitctl/
├── main.go               # Application entry point
├── internal/
│   ├── model/           # Data structures and business logic
│   └── ui/              # TUI implementation
└── go.mod
```

## Dependencies

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) - Terminal UI framework
- [Lipgloss](https://github.com/charmbracelet/lipgloss) - Style definitions

## License

MIT
