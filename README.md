# pomo-tui

A full-screen terminal pomodoro timer with a polished TUI, built in Go, designed for [`cmux`](https://github.com/manaflow-ai/cmux)

```
████   ███  █   █  ███        ████  █   █  ███
█  █  █   █ ██ ██ █   █        █    █   █   █
████  █   █ █ █ █ █   █  ███   █    █   █   █
█     █   █ █   █ █   █        █    █   █   █
█      ███  █   █  ███         █     ███   ███
```

## Features

- **Full-screen TUI** — takes over the terminal like a proper app
- **Pomodoro workflow** — Focus → Break → Focus → Long Break, with cycle tracking
- **Phase-colored UI** — warm coral for focus, teal for break, slate blue for long break
- **In-app settings** — customize all durations and cycle count without leaving the app
- **cmux notifications** — sends a notification via [`cmux`](https://github.com/manaflow-ai/cmux) when a timer ends
- **Terminal bell** — rings `\a` on phase completion for any terminal

## Installation

### From source

Requires Go 1.23+.

```sh
git clone https://github.com/dd7200/pomo-tui
cd pomo-tui
go build -o pomo-tui .
```

Move the binary somewhere on your `$PATH`:

```sh
mv pomo-tui /usr/local/bin/
```

Or add an alias to your `~/.zshrc` / `~/.bashrc`:

```sh
echo 'alias pomo-tui="/path/to/pomo-tui"' >> ~/.zshrc
source ~/.zshrc
```

## Usage

```sh
pomo-tui
```

### Key bindings

| Key | Action |
|-----|--------|
| `space` | Start / pause |
| `enter` | Start next phase (when complete) |
| `n` | Skip to next phase |
| `r` | Reset current timer |
| `s` | Open settings |
| `q` | Quit (with confirmation) |
| `ctrl+c` | Force quit |

## Settings

Press `s` to open the settings menu. Changes take effect on the next phase.

| Setting | Default |
|---------|---------|
| Focus duration | 25 min |
| Break duration | 5 min |
| Long break duration | 15 min |
| Cycles before long break | 4 |
| Notifications | on |

Settings are saved to `~/.config/pomo-tui/config.json`.

## Notifications

When a timer ends, pomo-tui:
1. Rings the terminal bell (`\a`)
2. Calls `cmux notify` if [cmux](https://github.com/manaflow-ai/cmux) is installed

cmux notifications can be toggled off in the settings menu. The terminal bell always fires regardless.

## License

MIT
