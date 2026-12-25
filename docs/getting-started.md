# Getting started

Install `stfu` (the release binary is `stfu.com`; the project is called stfu_ftp), open it for the first time and check that it works.

## Install

### Release binary

Each release ships one cross-platform file, `stfu.com`, built with [go-ape](https://go-ape.jairus.dev/). The same download runs on Windows, macOS and Linux, on both amd64 (x86-64) and arm64, so there is no per-platform binary or package to choose:

```bash
curl -fsSL https://github.com/skullvalanche/stfu_ftp/releases/latest/download/stfu.com -o stfu.com
chmod +x stfu.com
./stfu.com
```

On Windows, download `stfu.com` from the [latest release](https://github.com/skullvalanche/stfu_ftp/releases/latest) and run it from a terminal. It is not signed as a native macOS or Windows executable, so Gatekeeper or SmartScreen may warn about it; the release also publishes `SHA256SUMS`. See [Install](../README.md#install) in the README for details.

### With Go

With Go 1.26.10 or later:

```bash
go install github.com/skullvalanche/stfu_ftp/cmd/stfu@latest
```

Or from a clone of the repository:

```bash
git clone https://github.com/skullvalanche/stfu_ftp.git
cd stfu_ftp
go build -o stfu ./cmd/stfu
```

To build the cross-platform `stfu.com` yourself, see [Build](../README.md#build).

The standard library of earlier 1.26 releases has vulnerabilities, so `go.mod` requires the patched one. With the default settings the `go` command fetches that toolchain by itself.

stfu_ftp has its own releases; the original [lazyftp](https://github.com/MawCeron/lazyftp) is a separate project with its own packages and archives.

## Check the install

```bash
stfu --version
# or, for the release binary:
./stfu.com --version
```

It prints the version and exits.

## Open it

Run `stfu` (or `./stfu.com`) with no arguments. The connection dialog opens. The Local panel shows the folder you ran it from.

Press `?` at any time for the list of keys, and `Ctrl+C` to quit.

## Make your first connection

Follow [Your first transfer](index.md#your-first-transfer) to connect to a server and send a file. When you want a specific protocol or a saved server, see [Connecting](connecting.md).
