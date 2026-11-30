// Command mac-status shows CPU, RAM, GPU and network usage in the macOS menu
// bar, with graphs and battery details in its menu.
package main

import "github.com/toniarndt/mac-status/internal/menubar"

// version is set at build time (-ldflags "-X main.version=…"); other builds show "dev".
var version = "dev"

func main() {
	go exitWhenReplaced()
	menubar.Run(version)
}
