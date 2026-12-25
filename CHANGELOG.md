# Changelog

All notable changes to stfu_ftp are recorded here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project
adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

stfu_ftp began as a fork of [lazyftp](https://github.com/MawCeron/lazyftp) by Mauricio Cerón. The
history of the original project up to 0.5.1 is in
[lazyftp's changelog](https://github.com/MawCeron/lazyftp/blob/main/CHANGELOG.md); this file starts
with the fork.

## [0.2.0] - 2026-12-25

### Changed

- Releases now ship one cross-platform `stfu.com` built with [go-ape](https://go-ape.jairus.dev/), replacing the per-platform archives and deb/rpm packages. The same file runs on Windows, macOS and Linux on amd64 and arm64.

## [0.1.0] - 2026-12-25

### Added

- Mouse support: click to focus panes and fields, double-click to open a folder or `..`, the wheel scrolls the pane under the pointer, drag the dividers to resize the panes, and click the sort label or its arrow to cycle the sort column or reverse its order.
- A menu bar (`F10`) with File, Selection, Transfer, View and Help dropdowns, each item showing its key.
- Fields in the connection dialog for the folders Remote and Local open once connected.
- Clickable buttons in every dialog and prompt, styled like the menu bar titles.

### Changed

- Renamed to stfu_ftp, with its own `stfu_ftp` config folder and keyring service, so it can be installed beside lazyftp. The executable is `stfu` (built from `./cmd/stfu`).
- SFTP is the default protocol; a destination with no scheme or port uses SFTP.
- Delete, new folder, rename, permissions and go-to-path prompts are centered dialogs; the delete prompt names the folder it acts on.
- The connection dialog's actions are buttons in the dialog; the status bar no longer repeats the form's keys.
- The help screen aligns descriptions in one column and shows remapped keys from `[keys]`.
- Long Log lines wrap instead of being cut.

### Fixed

- The text on the colored pills in the top and bottom bars (`SFTP`, the version, `3 MARKED`, `OFFLINE`) was hard to read on some colors, such as the yellow of the marked count. It is now near black or near white, whichever contrasts more with the pill.
- On a light terminal, the log lines written at startup kept the dark theme's colors and looked faded, because the terminal reports its background after they are drawn. The Log is now drawn again when the colors change.
