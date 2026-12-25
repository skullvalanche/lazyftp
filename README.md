Every key is listed in [Keybindings](docs/keybindings.md), and every one of them can be changed with a `[keys]` table in `config.toml`:

```toml
[keys]
up = "u"      # was "- backspace h"
quit = "Q"
```
Restart lazyftp after a change; absent entries keep their defaults, and unknown names are ignored.

---
### Pane focus cycling

Set `tab_cycles_all = true` to make Tab and Shift+Tab cycle through all four panes (Local → Remote → Processes → Log) in a single loop, rather than staying within the Local/Remote and Log/Processes pairs. The default keeps the pair grouping.

It goes at the top of `config.toml`, above any `[section]` header:

```toml
tab_cycles_all = true

[keys]
quit = "Q"
```

Connecting, working with files, transfers, themes and troubleshooting each have a page in [docs/](docs/index.md).

<img src="https://capsule-render.vercel.app/api?type=rect&color=0:1E1E1E,100:5DCAA5&height=1" width="100%" />

## Architecture

<!-- readme-gen:start:architecture -->
```mermaid
graph LR
    UI["ui<br/>screen and keystrokes"] --> Client["client<br/>FTP, FTPS, SFTP"]
    UI --> Transfer["transfer<br/>background uploads and downloads"]
    Transfer --> Client
    UI --> Config["config<br/>config.toml, history, keyring"]
    Config --> Theme["theme<br/>file format and built-in themes"]
