package terminal

import (
	"os"
	"os/exec"
	"strconv"
	"strings"
)

func GetSize() (int, int) {
	cmd := exec.Command("stty", "size")
	cmd.Stdin = os.Stdin
	out, err := cmd.Output()
	if err != nil {
		return 24, 80
	}

	parts := strings.Fields(strings.TrimSpace(string(out)))
	if len(parts) != 2 {
		return 24, 80
	}

	rows, err1 := strconv.Atoi(parts[0])
	cols, err2 := strconv.Atoi(parts[1])
	if err1 != nil || err2 != nil {
		return 24, 80
	}

	return rows, cols
}

func FitGrid(grid [][]int, verbose bool) ([][]int, int, int) {
	termH, termW := GetSize()
	
	if verbose {
		termH = termH - 2
	}
	if termH < 3 {
		termH = 3
	}

	oldH := len(grid)
	oldW := len(grid[0])

	// If grid fits, add padding
	if oldH <= termH && oldW <= termW {
		newGrid := make([][]int, termH)
		padTop := (termH - oldH) / 2
		padLeft := (termW - oldW) / 2

		for i := 0; i < termH; i++ {
			newGrid[i] = make([]int, termW)
			for j := 0; j < termW; j++ {
				r := i - padTop
				c := j - padLeft
				if r >= 0 && r < oldH && c >= 0 && c < oldW {
					newGrid[i][j] = grid[r][c]
				}
			}
		}
		return newGrid, termH, termW
	}

	// If grid is bigger, crop it
	newH := termH
	if oldH < termH {
		newH = oldH
	}
	newW := termW
	if oldW < termW {
		newW = oldW
	}

	newGrid := make([][]int, newH)
	for i := 0; i < newH; i++ {
		newGrid[i] = make([]int, newW)
		for j := 0; j < newW; j++ {
			if i < oldH && j < oldW {
				newGrid[i][j] = grid[i][j]
			}
		}
	}

	return newGrid, newH, newW
}