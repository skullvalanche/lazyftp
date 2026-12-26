# stfu_ftp

stfu_ftp is a dual-pane terminal client for FTP, FTPS and SFTP: your local files on the left, the server on the right, and a transfer queue with a log below. It is a fork of [lazyftp](https://github.com/MawCeron/lazyftp) by Mauricio Cerón, reworked into a mouse-friendly TUI with a menu bar — see [Credits and license](#credits-and-license).

![stfu_ftp connecting over SFTP, uploading three large files and cancelling one from the dialog](assets/demo.gif)

<sub>Recorded with <a href="https://github.com/charmbracelet/vhs">VHS</a>; the tape is <a href="assets/demo.tape">assets/demo.tape</a>.</sub>

## What it does

- **Local and Remote panes** side by side, with Processes and Log underneath. SFTP is the default protocol; FTP and FTPS are there too.
- **Connection dialog** with favorites, recent servers, saved passwords in the system keyring, SSH key files, `~/.ssh/config` hosts, and optional folders for each panel to open once connected.
- **Transfers** run in the background: progress, speed and time left, cancel, overwrite questions, folder transfers with limits, and unfinished transfers offered back on the next connect.
- **Menu bar** (`F10` or click): File, Selection, Transfer, View and Help. Every item shows its shortcut, and items that cannot act right now are greyed out.
- **Mouse**: click panes, fields and buttons; double-click a folder to open it, a file for its info, or `..` to go up; the wheel scrolls the pane under the pointer; drag the dividers to resize the panes (Local|Remote, Processes|Log, files|bottom); click the sort label to cycle the column, or its arrow to reverse the order.
- **Dialogs** are centered overlays with clickable buttons for every choice, and every key shown on a button also works.
- **Keyboard-first**: every action has a key, remappable in `config.toml` under `[keys]`; `?` opens the help screen, which shows your current bindings.
- **Themes**, `--highlight-diff`, filtering, sorting by name/size/date, hidden files.

## Install

Each release ships one file, [`stfu.com`](https://github.com/skullvalanche/stfu_ftp/releases/latest/download/stfu.com), built with [go-ape](https://go-ape.jairus.dev/). It is a cross-platform binary: the same download runs on **Windows, macOS and Linux**, on both **amd64 (x86-64)** and **arm64**. There is no separate build or package to pick per platform, so you can copy the one file to a desktop, a Linux server or a NAS and run it there.

```bash
curl -fsSL https://github.com/skullvalanche/stfu_ftp/releases/latest/download/stfu.com -o stfu.com
chmod +x stfu.com
./stfu.com
```

On Windows, download `stfu.com` from the release page and run it from a terminal (for example `.\stfu.com` in PowerShell). It is a polyglot executable rather than a signed macOS or Windows binary, so Gatekeeper or SmartScreen may warn about it; the release also includes `SHA256SUMS`. Like any TUI, run it from a terminal. To install with Go 1.26.10 or later instead:

```bash
go install github.com/skullvalanche/stfu_ftp/cmd/stfu@latest
```

## Build

Requires Go 1.26.10 or later.

```bash
go build -o stfu ./cmd/stfu
```

To build the single cross-platform `stfu.com` yourself, install [go-ape](https://go-ape.jairus.dev/) and build with it:

```bash
go install github.com/JairusSW/go-ape/cmd/go-ape@v0.4.0
go-ape build --reproducible --no-control-flags -o stfu.com ./cmd/stfu
```

The binary is `stfu` when built with Go, or `stfu.com` from a release (the project and its config folder are `stfu_ftp`). Run `./stfu` or `./stfu.com` (add `--config config.toml` to use a specific config file). The connection dialog opens at start; the Local panel shows the folder you ran it from.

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

stfu_ftp began as a fork of [lazyftp](https://github.com/MawCeron/lazyftp) by Mauricio Cerón and continues under the MIT License; [LICENSE](LICENSE) keeps the original copyright notice alongside Skullvalanche's for the fork's changes. [CHANGELOG.md](CHANGELOG.md) lists stfu_ftp's changes; the original project's history up to 0.5.1 is in [lazyftp's changelog](https://github.com/MawCeron/lazyftp/blob/main/CHANGELOG.md).
