#!/bin/sh
# Installs mac-status for the current user: downloads the prebuilt Apple Silicon
# binary and its checksum list from GitHub (or takes them from a local bin folder
# given as argument), checks the binary and registers a LaunchAgent that starts
# it at login, restarts it after a crash and writes errors to a log file.
#
#   ./install.sh        download from GitHub
#   ./install.sh bin    install the local build from scripts/build.sh
set -eu

repository=toniarndt/mac-status
# The branch whose bin/ is downloaded; set back to main before merging.
branch=feat/llm-activity
binary_name=mac-status-darwin-arm64
local_dir="${1:-}"
label=com.github.toniarndt.mac-status
domain="gui/$(id -u)"
install_dir="$HOME/.local/bin"
binary="$install_dir/mac-status"
plist="$HOME/Library/LaunchAgents/$label.plist"
log="$HOME/Library/Logs/mac-status.log"

if [ "$(uname -m)" != arm64 ]; then
	echo "mac-status needs a Mac with Apple Silicon." >&2
	exit 1
fi

# Progress lines are bold and the result green, but only on a terminal, not in a log.
if [ -t 1 ]; then
	bold="$(printf '\033[1m')"
	green="$(printf '\033[32m')"
	reset="$(printf '\033[0m')"
else
	bold="" green="" reset=""
fi
step() { echo "${bold}==>${reset} $1"; }
# short prints a path with ~ in place of the home folder.
short() { echo "~${1#"$HOME"}"; }

action=Installed
if [ -e "$binary" ]; then
	action=Updated
fi

# fetch copies bin/<file> from the local folder, or downloads it from GitHub.
fetch() {
	if [ -n "$local_dir" ]; then
		cp "$local_dir/$1" "$2"
	else
		curl -fsSL "https://raw.githubusercontent.com/$repository/$branch/bin/$1" -o "$2"
	fi
}

mkdir -p "$install_dir" "$HOME/Library/LaunchAgents" "$HOME/Library/Logs"
# Download next to the target, so the final mv replaces the binary in one step.
download="$(mktemp "$install_dir/.mac-status.XXXXXX")"
checksums="$(mktemp "$install_dir/.mac-status-sums.XXXXXX")"
trap 'rm -f "$download" "$checksums"' EXIT

step "Downloading mac-status"
fetch "$binary_name" "$download"
fetch SHA256SUMS "$checksums"

step "Checking its SHA-256"
# SHA256SUMS, written by scripts/build.sh, has one "<sha256>  <file>" line per file in bin/.
expected_sha256="$(awk -v name="$binary_name" '$2 == name { print $1 }' "$checksums")"
actual_sha256="$(shasum -a 256 "$download" | cut -d ' ' -f 1)"
if [ -z "$expected_sha256" ]; then
	echo "SHA256SUMS has no entry for $binary_name; nothing was installed." >&2
	exit 1
fi
if [ "$actual_sha256" != "$expected_sha256" ]; then
	echo "The binary does not match its SHA-256 in SHA256SUMS; nothing was installed." >&2
	echo "  expected $expected_sha256" >&2
	echo "  got      $actual_sha256" >&2
	exit 1
fi
step "Installing to $(short "$binary")"
chmod 755 "$download"
mv "$download" "$binary"

step "Starting mac-status and adding it to login"
# KeepAlive restarts only after an unsuccessful exit, so Quit (exit 0) stays quit.
cat >"$plist" <<EOF
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key>
	<string>$label</string>
	<key>ProgramArguments</key>
	<array>
		<string>$binary</string>
	</array>
	<key>RunAtLoad</key>
	<true/>
	<key>KeepAlive</key>
	<dict>
		<key>SuccessfulExit</key>
		<false/>
	</dict>
	<key>StandardOutPath</key>
	<string>$log</string>
	<key>StandardErrorPath</key>
	<string>$log</string>
</dict>
</plist>
EOF

# Stop an older agent or a manually started instance; both fail when none runs.
launchctl bootout "$domain/$label" 2>/dev/null || true
pkill -x mac-status || true
launchctl bootstrap "$domain" "$plist"

# Give launchd a moment, then check that the menu bar item really started.
sleep 1
if ! pgrep -x mac-status >/dev/null; then
	echo "mac-status did not start; see $(short "$log")." >&2
	exit 1
fi

echo
echo "${green}${action} mac-status.${reset} It is now in your menu bar and starts at login."
echo "  Log:       $(short "$log")"
echo "  Update:    run the install command again"
echo "  Uninstall: https://github.com/$repository#uninstall"
