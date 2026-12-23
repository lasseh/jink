# jink

**Ink your JunOS config.** Terminal syntax highlighter for JunOS (Juniper Networks) configuration with real-time SSH session highlighting and pipe support.

![Demo](https://img.shields.io/badge/go-1.26+-blue.svg)

## Features

- Real-time syntax highlighting for SSH sessions
- Pipe configuration files for highlighted output
- Multiple color themes (Tokyo Night, Monokai, Nord, Solarized, etc.)
- Auto-detection of JunOS content with force mode override
- Recognizes JunOS-specific syntax:
  - Commands (`set`, `delete`, `show`, `commit`, etc.)
  - Sections (`system`, `interfaces`, `protocols`, etc.)
  - Protocols (`ospf`, `bgp`, `mpls`, `tcp`, etc.)
  - Interfaces (`ge-0/0/0`, `ae0`, `lo0`, `irb.100`, etc.)
  - IP addresses (IPv4, IPv6, prefixes)
  - Firewall actions (`accept`, `reject`, `discard`)
  - Comments and annotations

![Theme Demo](.github/jink-demo-theme.png "Themes")


## See Also

If you work with Cisco, check out [cink](https://github.com/lasseh/cink) — syntax highlighting won't fix your vendor choice, but it helps.

## Installation

### Binary Release

Download the latest archive for your platform from the [releases page](https://github.com/lasseh/jink/releases/latest), then extract it:

```bash
wget <release url>
sudo tar -zxvf jink_*_linux_amd64.tar.gz -C /usr/local/bin jink
```

### From Source

```bash
git clone https://github.com/lasseh/jink.git
cd jink
make build
make install  # Installs to $GOPATH/bin or ~/go/bin
```

### Go Install

```bash
go install github.com/lasseh/jink/cmd/jink@latest
```

## Usage

### SSH Sessions

Wrap your SSH command with `jink` for real-time highlighting:

```bash
jink ssh admin@192.168.1.1
jink ssh -p 2222 admin@router.example.com
```

The output of a `show` command is colored as show output. Other text is colored
as configuration, unless it looks like show output. Text that the remote side
styles itself, and full-screen programs such as `vim`, are left alone.

When stdin or stdout is not a terminal, the command runs without a PTY, so
redirected data isn't altered. Output is still colored if it goes to a terminal:

```bash
jink ssh admin@router "show version" > version.txt   # plain text
jink ssh admin@router < commands.txt
```

### Pipe Configuration Files

```bash
cat router-config.conf | jink
jink < backup-config.txt
```

### Select a Theme

```bash
jink -t monokai ssh admin@router
jink -t nord < config.conf
cat config.conf | jink -t solarized
```

### Force Highlighting

Skip auto-detection and always highlight (useful when detection fails):

```bash
cat config.conf | jink -f
ssh router "show configuration" | jink --force
```

## Themes

| Theme | Description |
|-------|-------------|
| `tokyonight` | Tokyo Night - soft, modern colors (default) |
| `vibrant` | Bright, high-contrast colors |
| `solarized` | Solarized Dark color scheme |
| `monokai` | Monokai-inspired colors |
| `nord` | Nord color palette |
| `catppuccin` | Catppuccin Mocha - pastel colors |
| `dracula` | Dracula - popular dark theme |
| `gruvbox` | Gruvbox Dark - retro groove |
| `onedark` | Atom One Dark |

Preview all themes:

```bash
make demo-all
```

## Shell Aliases

Create an alias to use `jink` as a drop-in replacement for `ssh`:

### Bash (~/.bashrc)

```bash
alias ssh='jink ssh'
alias jssh='jink ssh'
```

### Zsh (~/.zshrc)

```zsh
alias ssh='jink ssh'
alias jssh='jink ssh'
```

### Fish (~/.config/fish/config.fish)

```fish
alias ssh 'jink ssh'
alias jssh 'jink ssh'
```

After adding the alias, reload your shell or run `source ~/.bashrc` (or equivalent).

Now you can use `ssh` or `jssh` with automatic highlighting:

```bash
ssh admin@router           # Uses jink automatically
jssh admin@router          # Dedicated alias for JunOS highlighting
ssh -p 2222 admin@router   # All SSH arguments work normally
```

## Examples

### Basic SSH Session

```bash
$ jink ssh admin@core-router
admin@core-router> show configuration interfaces
```

### View Configuration with Highlighting

```bash
# From a file
cat /var/log/junos-backup.conf | jink

# From clipboard (macOS)
pbpaste | jink

# From clipboard (Linux)
xclip -o | jink
```

### Compare Themes

```bash
# Show sample config in each theme
make demo        # Default theme (Tokyo Night)
make demo-set    # Set-style configuration
make demo-all    # All themes side by side
```

## Building

```bash
make build       # Build binaries to build/
make install     # Install to Go bin directory
make test        # Run tests
make lint        # Run golangci-lint
make check       # Run all checks (lint + tests)
make clean       # Clean build artifacts
```

After cloning, run `make hooks` once to enable the pre-push hook, which runs `make check` before every push (bypass with `git push --no-verify`).

## Command Line Reference

```
jink [OPTIONS] [command] [args...]

OPTIONS:
    -f, --force           Always highlight (skip auto-detection)
    -t, --theme <name>    Color theme (see Themes section)
    -n, --no-highlight    Disable highlighting (pass-through mode)
        --color <when>    When to colorize: auto (default), always, never
                          auto = only when stdout is a terminal and NO_COLOR is unset
    -v, --version         Show version
    -h, --help            Show help

EXAMPLES:
    jink ssh admin@192.168.1.1
    jink -t monokai ssh admin@router
    cat config.conf | jink
    cat config.conf | jink -f
    jink < config.conf
```

## Library Usage

Use `jink` as a Go library in your own projects:

```bash
go get github.com/lasseh/jink
```

### Simple Highlighting

```go
import "github.com/lasseh/jink/highlighter"

// One-liner with default theme
colored := highlighter.Highlight(config)
fmt.Println(colored)
```

### With Custom Theme

```go
import "github.com/lasseh/jink/highlighter"

// Use a specific theme
hl := highlighter.NewWithTheme(highlighter.MonokaiTheme())
fmt.Println(hl.Highlight(config))

// Or get theme by name
hl.SetTheme(highlighter.ThemeByName("nord"))
fmt.Println(hl.Highlight(config))

// List available themes
fmt.Println(highlighter.ThemeNames()) // [tokyonight vibrant solarized ...]
```

### Streaming

`Highlight` works on complete text. For output that arrives in chunks, such as
a PTY, wrap the destination in a `Stream`. It lexes each chunk in the context of
its line and writes it at once. Only an escape sequence or UTF-8 character cut
off at the end of a chunk is held back until the next one.

```go
import "github.com/lasseh/jink/highlighter"

hl := highlighter.New()
stream := hl.NewStream(os.Stdout)

io.Copy(stream, ptmx)
stream.Flush() // writes anything still held back
```

Use `NewDetectingStream` to pass text through unchanged until it looks like
JunOS.

### Tokenization (for custom rendering)

```go
import "github.com/lasseh/jink/lexer"

lex := lexer.New(config)
tokens := lex.Tokenize()

for _, tok := range tokens {
    fmt.Printf("%s: %q\n", tok.Type, tok.Value)
    // Output: Command: "set"
    //         Section: "interfaces"
    //         Interface: "ge-0/0/0"
    //         IPv4Prefix: "192.168.1.0/24"
}
```

### Available Packages

| Package | Description |
|---------|-------------|
| `highlighter` | ANSI color highlighting with theme support |
| `lexer` | Tokenizer for JunOS config and show output |
| `terminal` | PTY wrapper for real-time highlighting (CLI-specific) |

## How It Works

1. **Lexer**: Tokenizes JunOS configuration text into meaningful tokens (commands, sections, IPs, interfaces, etc.)
2. **Highlighter**: Applies ANSI color codes based on token types and selected theme
3. **Terminal**: Wraps commands with a PTY for real-time output processing

Piped text is passed through unchanged until a line looks like JunOS. The output of a wrapped command is highlighted without that check.

## License

MIT
