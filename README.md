<p align="center">
  <img src="docs/logo.svg" alt="" width="64">
</p>
<h1 align="center">mac-status</h1>
<p align="center">A small menu bar helper that shows what your Mac is busy with.</p>
<p align="center">
  <img src="docs/menu-bar.png" alt="CPU, RAM, GPU and network in the menu bar" width="134">
  <br>
  <img src="docs/menu.png" alt="The mac-status menu with usage, network, disk and battery" width="261">
</p>

- CPU, RAM, GPU and network at a glance in the menu bar
- Two-minute graphs of usage, network and disk
- The battery's state and health
- Your Mac's chip, macOS version and uptime
- Local LLMs ([oMLX](https://github.com/jundot/omlx), [Ollama](https://ollama.com)): loaded models, prompt processing with progress, generation speed, cache efficiency and token totals, plus a small floating window to watch them live (menu → LLM Window)

oMLX is found through its `settings.json` (port and API key; the key is only sent to `127.0.0.1`). Ollama is read at `OLLAMA_HOST` or `127.0.0.1:11434`; its API has no live speed data, so it only lists the loaded models.

Tip: click a label in a graph, like `RAM 64%`, to hide that line.

## Install

Needs a Mac with Apple Silicon.

```sh
curl -fsSL https://raw.githubusercontent.com/toniarndt/mac-status/main/install.sh | sh
```

The script downloads the prebuilt binary to `~/.local/bin`, checks its SHA-256 and adds a LaunchAgent that starts mac-status at login and restarts it after a crash. Run the same command again to update.

## Uninstall

```sh
launchctl bootout gui/$(id -u)/com.github.toniarndt.mac-status; rm -f ~/Library/LaunchAgents/com.github.toniarndt.mac-status.plist ~/.local/bin/mac-status ~/Library/Logs/mac-status.log
```

## Troubleshooting

Errors are written to `~/Library/Logs/mac-status.log`. To restart mac-status:

```sh
launchctl kickstart -k gui/$(id -u)/com.github.toniarndt.mac-status
```

## License

mac-status is free and open source under the [MIT License](LICENSE). You can use, change and share it, also commercially, as long as you keep the copyright notice.
