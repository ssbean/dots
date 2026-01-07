# dots

A simple symlink-based dotfiles manager written in Go, similar to GNU stow.

## Installation

```bash
go install github.com/ssbean/dots/cmd/dots@latest
```

Or build from source:

```bash
git clone https://github.com/ssbean/dots
cd dots
go build -o dots ./cmd/dots
```

## Usage

### Initialize

Point dots to your dotfiles repository:

```bash
dots init ~/dotfiles
```

### Structure

Your dotfiles repository should have directories (packages) containing files that mirror your home directory structure:

```
~/dotfiles/
├── vim/
│   └── .vimrc           # Will symlink to ~/.vimrc
├── zsh/
│   ├── .zshrc           # Will symlink to ~/.zshrc
│   └── .zsh/            # Will symlink to ~/.zsh/
│       └── aliases.zsh
└── git/
    └── .gitconfig       # Will symlink to ~/.gitconfig
```

### Commands

```bash
# List available packages
dots list

# Link a package (creates symlinks)
dots link vim

# Link multiple packages
dots link vim zsh git

# Unlink a package (removes symlinks)
dots unlink vim

# Show status of all packages
dots status

# Show status of specific package
dots status vim
```

### Flags

```bash
-n, --dry-run         # Show what would happen without making changes
-f, --force           # Overwrite existing files (backs up first)
-t, --target <dir>    # Link to dir instead of $HOME
```

### Examples

```bash
# Preview what linking would do
dots link -n vim

# Force link (backs up existing files)
dots link -f vim

# Link to a different directory
dots link --target /tmp/test vim
```

## Configuration

Config is stored at `~/.config/dots/config.yaml`:

```yaml
repo: /Users/you/dotfiles
backup_dir: /Users/you/.local/share/dots/backups
```

## License

MIT
