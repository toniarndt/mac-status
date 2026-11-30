<p align="center">
  <img src="docs/logo.svg" alt="" width="64">
</p>
<h1 align="center">mac-status</h1>
<p align="center">A small menu bar helper that shows what your Mac is busy with.</p>
<p align="center">
  <img src="docs/menu-bar.png" alt="CPU, RAM, GPU and network in the menu bar" width="131">
  <br>
  <img src="docs/menu.png" alt="The mac-status menu with usage, network, disk and battery" width="261">
</p>

- CPU, RAM, GPU and network at a glance in the menu bar
- Two-minute graphs of usage, network and disk
- The battery's state and health
- Your Mac's chip, macOS version and uptime

Tip: click a label in a graph, like `RAM 64%`, to hide that line.

Want to see what your local LLMs and Claude Code are doing? Use the companion app [llm-status](https://github.com/toniarndt/llm-status).

## Install

Needs a Mac with Apple Silicon and [Homebrew](https://brew.sh).

```sh
brew install toniarndt/tap/mac-status
brew services start mac-status
```

`brew services` starts mac-status at login and restarts it after a crash. Update with `brew upgrade mac-status`; the running mac-status then restarts itself with the new version.

### Switching from the install script

Earlier versions were installed with a script. Remove that copy before installing with Homebrew, or two mac-status items will run:

```sh
launchctl bootout gui/$(id -u)/com.github.toniarndt.mac-status; rm -f ~/Library/LaunchAgents/com.github.toniarndt.mac-status.plist ~/.local/bin/mac-status ~/Library/Logs/mac-status.log
```

## Uninstall

```sh
brew services stop mac-status; brew uninstall mac-status
```

## Troubleshooting

Errors are written to `$(brew --prefix)/var/log/mac-status.log`. To restart mac-status:

```sh
brew services restart mac-status
```

## License

mac-status is free and open source under the [MIT License](LICENSE). You can use, change and share it, also commercially, as long as you keep the copyright notice.
