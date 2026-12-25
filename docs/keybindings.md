# Keybindings

The keys in stfu_ftp, by where they work. Press `?` in the app for the same list. A `/` between two keys means either one works.

## Customizing the keys

Every key above is the default. You can change any of them with a `[keys]` table in `config.toml` (the config file sits in your user config directory; see [Configuration](configuration.md)). Each entry maps a name to one or more keys, space-separated:

```toml
[keys]
up = "u"        # was "- backspace h"
quit = "Q"     # was "q"
sort_next = "x" # was "s"
```

Restart stfu_ftp after a change; absent entries keep their defaults, and unknown names are ignored.

### Tab cycling through all panes

By default `Tab` stays within a pair (Local/Remote or Log/Processes) and `Shift+Tab` jumps between the pairs. Set `tab_cycles_all` to make `Tab` loop through Local → Remote → Processes → Log, and `Shift+Tab` loop backwards.

It is a top-level setting, not a key name, so it goes above `[keys]` and any other `[section]` header. Anywhere else it is silently ignored.

```toml
tab_cycles_all = true

[keys]
quit = "Q"
```

### Names

The names below are the ones you can override.

Anywhere:

| Name | Default | What it does |
|------|---------|--------------|
| `quit` | `q` `Q` | Quit. Asks first if transfers are running |
| `menu` | `F10` | Open the menus |
| `help` | `?` | Open the help screen |
| `connect` | `Ctrl+L` | Open the connection dialog |
| `disconnect` | `Ctrl+X` | Disconnect without quitting |
| `switch` | `Tab` | Switch panel within the current group |
| `switch_zone` | `Shift+Tab` | Switch between the two groups |
| `upload` | `U` | Upload or download the marked files, whatever panel has focus |
| `download` | `D` | Upload or download the marked files, whatever panel has focus |
| `cancel_transfers` | `c` | Cancel a transfer: pick one from those running or queued, then confirm |
| `quit_now` | `Ctrl+C` | Quit from the quit dialog at once |
| `esc` | `esc` | The shared Esc key |
| `cancel_connecting` | `esc` | Abandon a connection attempt |
| `cancel_connection` | `esc` | Close the connection dialog |
| `cancel_help` | `esc` | Close the help screen |
| `cancel_file_info` | `esc` | Close the file info box |

File panels:

| Name | Default | What it does |
|------|---------|--------------|
| `open` | `enter` `l` | Open a folder, or show a file's exact size and full timestamp |
| `up` | `-` `Backspace` `h` | Go up one level |
| `mark` | `Space` | Mark or unmark a file or folder |
| `transfer` | `t` | Transfer: upload from Local, download from Remote |
| `refresh` | `r` | Read the current folder again |
| `sort_next` | `s` | Cycle the sort column |
| `sort_flip` | `S` | Reverse the sort direction |
| `jump` | `:` | Jump to a path |
| `toggle_hidden` | `Ctrl+H` | Show or hide hidden files, for this panel only |
| `mkdir` | `Ctrl+N` | Create a folder |
| `rename` | `F2` | Rename the file or folder under the cursor |
| `delete` | `d` | Delete the selected or marked files |
| `chmod` | `m` | Change permissions of the selected files, over SFTP only |
| `jump_go` | `enter` | Confirm the jump |
| `jump_cancel` | `esc` | Cancel the jump |
| `mkdir_confirm` | `enter` | Confirm the new folder |
| `mkdir_cancel` | `esc` | Cancel the new folder |
| `rename_confirm` | `enter` | Confirm the rename |
| `rename_cancel` | `esc` | Cancel the rename |
| `chmod_confirm` | `enter` | Apply the mode |
| `chmod_cancel` | `esc` | Cancel the mode |
| `delete_confirm` | `enter` | Confirm the delete |
| `delete_cancel` | `esc` | Cancel the delete |

Connection dialog:

| Name | Default | What it does |
|------|---------|--------------|
| `next_field` | `Tab` | Next field |
| `prev_field` | `Shift+Tab` | Previous field |
| `protocol_prev` | `left` | Previous protocol |
| `protocol_next` | `right` `Space` | Next protocol |
| `protocol` | `left` `right` | Protocol field display copy |
| `submit` | `enter` | Connect |
| `favorites` | `Ctrl+O` | Open the favorites list |
| `history` | `Ctrl+R` | Open the recent connections |
| `save_favorite` | `Ctrl+S` | Save the connection as a favorite |
| `list_move` | `up` `down` | Move in the favorites and recent lists |
| `list_fill` | `enter` | Connect to the selected favorite |
| `list_change` | `e` | Edit the selected favorite |
| `list_remove` | `d` | Delete the selected favorite |
| `save_confirm` | `enter` | Confirm the save |
| `save_pass` | `Tab` | Move to the password field |
| `replace_ok` | `y` | Replace the existing favorite |
| `back` | `esc` | Back to the form |

Dialogs about files that exist:

| Name | Default | What it does |
|------|---------|--------------|
| `conflict_overwrite` | `o` | Overwrite |
| `conflict_skip` | `s` | Skip |
| `conflict_rename` | `r` | Rename |
| `conflict_per_file` | `f` | Ask about each file |
| `conflict_all` | `a` | Apply the answer to all |
| `conflict_rest` | `a` | Apply the answer to the rest of the batch |
| `conflict_esc_skip` | `esc` | Skip the file in one-by-one mode |
| `conflict_abandon` | `esc` | Abandon the batch |

Cancel-transfer dialog:

| Name | Default | What it does |
|------|---------|--------------|
| `cancel_pick` | `enter` | Pick the transfer to cancel |
| `cancel_confirm` | `enter` | Confirm the cancellation |
| `cancel_close` | `esc` | Close the dialog |

Quit dialog:

| Name | Default | What it does |
|------|---------|--------------|
| `quit_confirm` | `enter` | Quit |
| `quit_stay` | `esc` | Stay |

Pending transfers dialog:

| Name | Default | What it does |
|------|---------|--------------|
| `pending_requeue` | `enter` | Queue the listed transfers again |
| `pending_discard` | `d` | Discard them |
| `pending_later` | `esc` | Keep them for the next connection |

Host key prompt:

| Name | Default | What it does |
|------|---------|--------------|
| `host_key_trust` | `y` | Trust the host key |
| `host_key_reject` | `n` `esc` | Reject the host key |

The Log and Processes scroll keys (`j` `k`, `Up` `Down`, `PgUp`, `PgDn`) come from the viewport component and are not remappable.

## Anywhere

| Key | What it does |
|-----|--------------|
| `Ctrl+L` | Open the connection dialog |
| `Ctrl+X` | Disconnect without quitting. Refused while a transfer is running |
| `?` | Open the help screen. Scroll with `j` and `k` or `PgUp` and `PgDn`. `Esc` or `?` closes it |
| `Tab` | Switch panel within the current group: Local and Remote, or Log and Processes |
| `Shift+Tab` | Switch between the Local and Remote group and the Log and Processes group |
| `U` / `D` | Upload or download whichever side has marked files, whatever panel has the focus |
| `c` | Cancel a transfer: pick one from those running or queued, then confirm |
| `q` / `Q` | Quit. Asks first if transfers are running |
| `F10` | Open the menus |
| `Ctrl+C` | Quit from anywhere, including dialogs. With transfers running it asks first, and pressed again it quits at once |

## File panels

These work in both the Local and the Remote panel.

| Key | What it does |
|-----|--------------|
| `j` / `↓`, `k` / `↑` | Move down, move up |
| `l` / `Enter` | Open a folder, or show a file's exact size and full timestamp |
| `h` / `-` / `Backspace` | Go up one level |
| `Space` | Mark or unmark a file or folder |
| `t` | Transfer: upload from Local, download from Remote |
| `r` | Read the current folder again |
| `s` / `S` | Cycle the sort column, reverse the sort direction |
| `:` | Jump to a path. `Enter` goes, `Esc` cancels |
| `/` | Filter the listing by fuzzy match. `Esc` clears the filter |
| `Ctrl+H` | Show or hide hidden files, for this panel only |
| `Ctrl+N` | Create a folder. `Enter` confirms, `Esc` cancels |
| `F2` | Rename the file or folder under the cursor. `Enter` confirms, `Esc` cancels |
| `d` | Delete the selected or marked files. `Enter` confirms, `Esc` cancels |
| `m` | Change permissions of the selected or marked files, over SFTP only. Type the mode in octal, `Enter` applies, `Esc` cancels |

## Log and Processes

| Key | What it does |
|-----|--------------|
| `↑` / `k`, `↓` / `j` | Scroll up, scroll down |
| `b` / `PgUp`, `f` / `PgDn` | Page up, page down |
| `Tab` | Switch between Log and Processes |

## Connection dialog

| Key | What it does |
|-----|--------------|
| `Tab` | Next field |
| `Shift+Tab` | Previous field |
| `←` / `→` / `Space` | Change the protocol, on the Proto field |
| `Enter` | Connect |
| `Ctrl+S` | Save the connection as a favorite |
| `Ctrl+O` | Open the favorites list, which also shows servers from `~/.ssh/config` |
| `Ctrl+R` | Open the recent connections |
| `Esc` | Close the dialog, or give up on an attempt in progress |

In the favorites and recent lists, `Enter` connects and `e` fills the form so you can edit it first. In the favorites list, `d` deletes one.

## Dialogs about files that exist

| Key | What it does |
|-----|--------------|
| `o` | Overwrite |
| `s` | Skip |
| `r` | Rename: transfer under the first free numbered name |
| `f` | For a folder, ask about each file that exists |
| `a` | Apply the answer to the rest of the batch or folder |
| `c` | Cancel the transfer, in one-by-one mode |
| `Esc` | Abandon the batch, or skip the file in one-by-one mode |

See [Transfers](transfers.md) for what each answer does.

## Pending transfers dialog

| Key | What it does |
|-----|--------------|
| `Enter` | Queue the listed transfers again |
| `d` | Discard them |
| `Esc` | Keep them for the next connection |
