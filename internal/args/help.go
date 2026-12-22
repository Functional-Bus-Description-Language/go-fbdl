package args

import (
	"fmt"
	"os"
)

var helpMsg string = `Functional Bus Description Language compiler front-end written in Go.
Version: %s

Usage:
  fbdl [flags] [parameters] main.fbd > bus.json
  fbdl -html registers.html main.fbd > bus.json
  fbdl bus.json > registers.html

An FBDL input produces a registerified bus in JSON. A .json input produces
a self-contained HTML register map. Both write to stdout.

Flags:
  -help     Display help.
  -version  Display version.
  -debug    Print debug messages.
  -add-timestamp  Add bus generation timestamp. The timestamp is not included
                  in the ID calculation. The timestamp is always placed at the
                  end of the bus address space.

Parameters:
  -main name     Name of the main bus. Useful for testbenches.
  -const [path]  Dump package constants to a file (default path is const.json).
  -html [path]   Also write an HTML register map during FBDL compilation
                 (default path is reg.html).
`

func printHelp() {
	fmt.Printf(helpMsg, Version)
	os.Exit(0)
}
