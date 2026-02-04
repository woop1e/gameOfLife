package usage

import (
	"flag"
	"fmt"
	"os"
)

func UsageAndExit() {
	fmt.Fprintf(os.Stderr, "Usage: go run main.go [options]\n\n")
	fmt.Fprintf(os.Stderr, "Game of Life Simulator\n")
	fmt.Fprintf(os.Stderr, "Provide grid size and elements (. - dead and # - alive)\n\n")
	fmt.Fprintf(os.Stderr, "Options:\n")
	flag.PrintDefaults()
	fmt.Fprintf(os.Stderr, "\nExamples:\n")
	fmt.Fprintf(os.Stderr, "  go run main.go --random=10x10 --colored\n")
	fmt.Fprintf(os.Stderr, "  go run main.go --file=grid.txt --verbose --delay-ms=1000\n")
	fmt.Fprintf(os.Stderr, "  go run main.go --edges-portal --footprints\n")
	fmt.Fprintf(os.Stderr, "  go run main.go --fullscreen --colored\n")
	os.Exit(0)
}