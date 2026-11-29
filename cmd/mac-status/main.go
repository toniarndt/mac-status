// Command mac-status shows CPU, RAM, GPU and network usage in the macOS menu
// bar, with graphs and battery details in its menu.
package main

import "github.com/toniarndt/mac-status/internal/menubar"

func main() {
	menubar.Run()
}
