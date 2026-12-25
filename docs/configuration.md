# Configuration

The command-line flags, the options in `config.toml`, and the files stfu_ftp keeps.

## Command-line flags

```bash
stfu [flags] [destination]
```

Flags go before the destination. An invalid flag prints the usage and exits with status 2.

| Flag | What it does |
|------|--------------|
| `--config <path>` | Read `config.toml` from this path instead of the default user config location. A missing file is the same as a fresh config: the built-in defaults apply |
| `--verbose` | Show the FTP control dialogue in the Log. SFTP has no such dialogue, so it shows one line per request instead |
| `--log-file <path>` | Write the log to a file as well, appending to it. A new file is created readable only by you, and an existing one is tightened to match |
| `--no-nerd-fonts` | Use plain Unicode symbols instead of Nerd Font icons |
| `--highlight-diff` | Mark files that differ between Local and Remote, by name, and by size when both share a name |
| `-i`, `--identity <path>` | SFTP private key to try first |
| `--protocol <ftp\|ftps\|sftp>` | Protocol for the destination, when it has no scheme |
| `--version` | Print the version and exit |

The destination can be a favorite, a `Host` from `~/.ssh/config`, `user@host`, `user@host:port` or a URL such as `sftp://ana@nas.lan:2222`. See [Connecting](connecting.md).

## config.toml

`config.toml` sits in the config directory (see below). It holds your favorites and these options, all optional. [config.toml.example](../config.toml.example) is a starting point you can copy.

| Option | Default | What it does |
|--------|---------|--------------|
| `theme` | built-in colors | Name of a theme, without `.toml`. See [Theming](theming.md) |
| `max_transfers` | `5` | Transfers that run at once. At most `10` |
| `max_transfer_depth` | `64` | Folder levels a folder transfer may go down |
| `max_transfer_entries` | `100000` | Files and folders a folder transfer may handle |
| `max_transfer_bytes` | no limit | Total bytes a folder transfer may move. `0` or absent means no limit |
| `tab_cycles_all` | `false` | `Tab` and `Shift+Tab` loop through all four panes. See [Keybindings](keybindings.md#tab-cycling-through-all-panes) |
| `keys` | built-in keys | A table remapping any key. See [Keybindings](keybindings.md) |

```toml
theme = "catppuccin-mocha"
max_transfers = 3
max_transfer_depth = 64
max_transfer_entries = 100000
max_transfer_bytes = 10737418240  # 10 GB
tab_cycles_all = true

[keys]
up = "u"   # go up was "- backspace h"
quit = "Q" # quit was "q"
```

A negative value, or a `max_transfers` above 10, is replaced and the Log says so. stfu_ftp reads the file at start, so restart it after a change.

## Where files live

stfu_ftp keeps its files in a `stfu_ftp` folder inside your user config directory:

| System | Config directory |
|--------|------------------|
| Linux | `~/.config/stfu_ftp/` |
| macOS | `~/Library/Application Support/stfu_ftp/` |
| Windows | `%AppData%\stfu_ftp\` |

| File | What it holds |
|------|---------------|
| `config.toml` | Favorites and the options above. Never a password |
| `history.toml` | The last ten successful connections: protocol, host, port and user |
| `pending.toml` | Transfers that were unfinished when you quit. See [Transfers](transfers.md) |
| `themes/` | Your own theme files. See [Theming](theming.md) |

Passwords you choose to remember are stored in the system keyring: Secret Service on Linux, Keychain on macOS, Credential Manager on Windows.

## Environment

`NO_COLOR` turns off colors, and wins over any theme.
