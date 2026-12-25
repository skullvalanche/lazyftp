# Getting started

Install the `stfu` binary (the project is called stfu_ftp), open it for the first time and check that it works.

## Install

The usual way to get stfu is to build it yourself. With Go 1.26.10 or later:

```bash
go install github.com/skullvalanche/stfu_ftp/cmd/stfu@latest
```

Or from a clone of the repository:

```bash
git clone https://github.com/skullvalanche/stfu_ftp.git
cd stfu_ftp
go build -o stfu ./cmd/stfu
```

For a static Linux binary, such as for a NAS:

```bash
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o stfu_linux ./cmd/stfu
```

The standard library of earlier 1.26 releases has vulnerabilities, so `go.mod` requires the patched one. With the default settings the `go` command fetches that toolchain by itself.

Packages and release archives from the original lazyftp project do not apply to this fork; install [lazyftp](https://github.com/MawCeron/lazyftp) separately if you want that instead.

## Check the install

```bash
stfu --version
```

It prints the version and exits.

## Open it

Run `stfu` with no arguments. The connection dialog opens. The Local panel shows the folder you ran it from.

Press `?` at any time for the list of keys, and `Ctrl+C` to quit.

## Make your first connection

Follow [Your first transfer](index.md#your-first-transfer) to connect to a server and send a file. When you want a specific protocol or a saved server, see [Connecting](connecting.md).
