package display

import (
	"crunch03/internal/flags"
	"fmt"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[41m"
	Yellow = "\033[43m"
	Blue   = "\033[44m"
)

func ClearScreen() {
	fmt.Print("\033[2J\033[H")
}

func PrintGrid(h, w int, grid [][]int, tick int, footprints [][]bool) {
	if flags.Verbose {
		fmt.Printf("Tick : %d | Size: %dx%d | Delay: %dms\n", tick, h, w, flags.DelayMs)
	}
	for i := 0; i < h; i++ {
		for j := 0; j < w; j++ {
			if grid[i][j] == 1 {
				if flags.Colored {
					fmt.Print(Yellow + "x" + Reset)
				} else {
					fmt.Print("x")
				}
			} else if flags.Footprints && footprints != nil && footprints[i][j] {
				if flags.Colored {
					fmt.Print(Blue + "∘" + Reset)
				} else {
					fmt.Print("∘")
				}
			} else {
				if flags.Colored {
					fmt.Print(Red + "." + Reset)
				} else {
					fmt.Print(".")
				}
			}
		}
		fmt.Println()
	}
}