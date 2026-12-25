# stfu_ftp

stfu_ftp is a dual-pane terminal client for FTP, FTPS and SFTP: your local files on the left, the server on the right, and a transfer queue with a log below. It is a fork of [lazyftp](https://github.com/MawCeron/lazyftp) by Mauricio Cerón, reworked into a mouse-friendly TUI with a menu bar — see [Credits and license](#credits-and-license).

## What it does

- **Local and Remote panes** side by side, with Processes and Log underneath. SFTP is the default protocol; FTP and FTPS are there too.
- **Connection dialog** with favorites, recent servers, saved passwords in the system keyring, SSH key files, `~/.ssh/config` hosts, and optional folders for each panel to open once connected.
- **Transfers** run in the background: progress, speed and time left, cancel, overwrite questions, folder transfers with limits, and unfinished transfers offered back on the next connect.
- **Menu bar** (`F10` or click): File, Selection, Transfer, View and Help. Every item shows its shortcut, and items that cannot act right now are greyed out.
- **Mouse**: click panes, fields and buttons; double-click a folder to open it, a file for its info, or `..` to go up; the wheel scrolls the pane under the pointer; drag the dividers to resize the panes (Local|Remote, Processes|Log, files|bottom); click the sort label to cycle the column, or its arrow to reverse the order.
- **Dialogs** are centered overlays with clickable buttons for every choice, and every key shown on a button also works.
- **Keyboard-first**: every action has a key, remappable in `config.toml` under `[keys]`; `?` opens the help screen, which shows your current bindings.
- **Themes**, `--highlight-diff`, filtering, sorting by name/size/date, hidden files.

stfu_ftp keeps its own files apart from lazyftp: config, history and pending transfers live in a `stfu_ftp` config folder, and saved passwords use the `stfu_ftp` keyring service. A lazyftp install is left untouched and both can be installed side by side.

## Build

Requires Go 1.26.10 or later.

```bash
go build -o stfu ./cmd/stfu
```

For a static Linux x86-64 binary, such as for a NAS:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o stfu_linux ./cmd/stfu
```

The binary is `stfu` (the project and its config folder are `stfu_ftp`). Run `./stfu` (add `--config config.toml` to use a specific config file). The connection dialog opens at start; the Local panel shows the folder you ran it from.

## Documentation

- [Documentation index](docs/index.md): a guided first transfer and links to every guide
- [Getting started](docs/getting-started.md)
- [Connecting](docs/connecting.md)
- [Working with files](docs/files.md)
- [Transfers](docs/transfers.md)
- [Keybindings](docs/keybindings.md)
- [Configuration](docs/configuration.md): `config.toml` options, flags and where files live
- [Themes](docs/theming.md)
- [Troubleshooting](docs/troubleshooting.md)
- [config.toml.example](config.toml.example): every option commented out

## Credits and license

stfu_ftp began as a fork of [lazyftp](https://github.com/MawCeron/lazyftp) by Mauricio Cerón and continues under the MIT License; the original copyright notice is kept in [LICENSE](LICENSE). The history up to 0.5.1 in [CHANGELOG.md](CHANGELOG.md) is lazyftp's; stfu_ftp's changes are listed above it and the rest of the documentation describes this fork.
