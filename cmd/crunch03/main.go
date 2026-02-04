package main

import (
	"crunch03/internal/display"
	"crunch03/internal/flags"
	"crunch03/internal/grid"
	"crunch03/internal/input"
	"crunch03/internal/terminal"
	"crunch03/internal/usage"
	"flag"
	"fmt"
	"os"
	"time"
)

func main() {
	flags.SetupFlags()
	flag.Usage = usage.UsageAndExit
	flag.Parse()

	if flags.Help {
		usage.UsageAndExit()
	}

	var (
		h     int
		w     int
		board [][]int
		err   error
	)

	if flags.File != "" {
		h, w, board, err = input.FileInput(flags.File)
	} else if flags.Random != "" {
		h, w, board, err = input.RandomInput(flags.Random)
	} else {
		h, w, board, err = input.UserInput()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Input error! : %v\n", err)
		os.Exit(1)
	}

	if flags.Fullscreen {
		board, h, w = terminal.FitGrid(board, flags.Verbose)
	}

	var footprints [][]bool
	if flags.Footprints {
		footprints = make([][]bool, h)
		for i := range footprints {
			footprints[i] = make([]bool, w)
		}
		for i := 0; i < h; i++ {
			for j := 0; j < w; j++ {
				if board[i][j] == grid.Live {
					footprints[i][j] = true
				}
			}
		}
	}

	tick := 0
	delay := time.Duration(flags.DelayMs) * time.Millisecond

	display.ClearScreen()
	display.PrintGrid(h, w, board, tick, footprints)

	for {
		tick++
		time.Sleep(delay)
		board = grid.NextGeneration(board, flags.EdgesPortal, footprints)
		display.ClearScreen()
		display.PrintGrid(h, w, board, tick, footprints)
		if !grid.LiveCells(board) {
			break
		}
	}

	if flags.Verbose {
		fmt.Printf("Ended at tick %d - no live cells\n", tick)
	}
}