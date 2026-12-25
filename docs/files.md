# Working with files

How to move around the Local and Remote panels, find a file, select several, and create, rename, delete or change files. The keys are the same in both panels, except where a step says otherwise.

## Move around

| To | Press |
|----|-------|
| Move the cursor | `j` and `k`, or `↓` and `↑` |
| Open a folder | `l` or `Enter` |
| Go up one level | `h`, `-` or `Backspace` |
| Switch between the Local and Remote panels | `Tab` |
| Read the folder again | `r` |

The Local panel starts in the directory you ran stfu_ftp from. The Remote panel starts where the server puts you after login.

To go straight to a path, press `:`, type it and press `Enter`. `Esc` cancels. A path that starts with `/` is taken as it is, and anything else is relative to the folder you are in. In the Local panel, `~` stands for your home directory.

Pressing `Enter` on a file shows its exact size and full timestamp.

## Menus

Press `F10` or click a title on the top line. Arrows move, `Enter` runs the item and `Esc` closes. Each item shows its key, and items that cannot do anything right now are greyed out. In a window narrower than 80 columns, View also switches between the Local and Remote panels.

## Use the mouse

- Click a file to select it and focus its panel.
- Delete, new folder, rename, permissions and go to path ask in a dialog. Every dialog has buttons you can click, labelled with their keys.
- While you type a filter, and after you apply it, the status bar has buttons to apply or clear it.
- Double-click to open a folder, or to see a file's details, as `Enter` does.
- Double-click `..` above the list to go to the parent folder.
- The wheel works on the panel under the pointer without moving the focus. It moves the cursor in the file panels and scrolls Log and Processes.
- Drag a divider to resize the panes: the line between Local and Remote, the line between Processes and Log, the line above Processes and Log, and in a window under 80 columns the line between the stacked Processes and Log. Each divider moves on its own. Panes keep a minimum size, and the layout resets when stfu_ftp restarts.

## Find a file

Press `/` and type part of a name. The listing narrows to fuzzy matches and a counter such as `12/340` shows how many of the files match. `Esc` clears the filter.

Press `s` to cycle the sort column between Name, Size and Date, and `S` to reverse the direction. The current column and its direction (`▲` or `▼`) are on the path line: click the column name there to cycle the column, or the arrow to reverse it. Folders always come first, whatever the column.

Hidden files, the ones whose names start with a dot, are not shown. `Ctrl+H` shows or hides them, one panel at a time.

To see what differs between the two sides, start stfu_ftp with `--highlight-diff`. It marks files that are on only one side, or that have a different size.

## Select several files

Press `Space` on a file or folder to mark it, and again to unmark it. Transfer (`t`), delete (`d`) and permissions (`m`) act on the marked files, or on the file under the cursor when none is marked. Rename (`F2`) always acts on the file under the cursor.

Marks are cleared when the folder is listed again, for example when you change folder or press `r`.

## Create a folder

Press `Ctrl+N`, type the name and press `Enter`. The folder is created in the folder the panel shows. `Esc` cancels.

## Rename a file or folder

Put the cursor on it and press `F2`. The name appears in an input, ready to edit. Press `Enter` to rename, or `Esc` to cancel. Nothing happens if the name is empty or unchanged.

## Delete files

Select or mark what you want to remove and press `d`. The path line asks `Delete "name"?` for one item or `Delete 3 items?` for several. `Enter` confirms and `Esc` cancels.

Deleting a folder removes everything inside it, and there is no trash: a deleted file is gone. If some items cannot be deleted, the Log names them, and the rest are still removed.

## Change permissions

This works on the Remote panel over SFTP. With FTP or FTPS, stfu_ftp reports that permissions can only be changed over SFTP.

1. Select or mark the remote files and press `m`.
2. The input on the path line starts with the current permissions in octal, such as `644`. On a symbolic link, and on a file with mode `000`, it starts empty, because the listing does not report a usable mode.
3. Type the new mode as 3 or 4 octal digits, up to `0777`, such as `644` or `0644`. Anything else is refused with `Invalid mode`.
4. Press `Enter` to apply it, or `Esc` to cancel.

The setuid, setgid and sticky bits a file already has are kept. The Log shows one line per file, for example `Changed permissions of report.pdf to 644`, and a line with the error for any that failed. The panel reloads afterwards.
