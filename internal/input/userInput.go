package input

import (
	"bufio"
	"crunch03/internal/grid"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func UserInput() (int, int, [][]int, error) {
	fmt.Print("Type the size of grid (H W): ")
	scanner := bufio.NewScanner(os.Stdin)

	var first string
	for scanner.Scan() {
		first = strings.TrimSpace(scanner.Text())
		if first != "" {
			break
		}
	}

	if first == "" {
		return 0, 0, nil, fmt.Errorf("no input")
	}

	parts := strings.Fields(first)
	if len(parts) != 2 {
		return 0, 0, nil, fmt.Errorf("first line should contain 2 integers, hight, width")
	}

	h, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid hight : %v", err)
	}
	w, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid width : %v", err)
	}

	if h < 3 || w < 3 || h>10000 || w>10000 {
		return 0, 0, nil, fmt.Errorf("invalid grid size. Minimum grid size - 3x3 | Maximum grid size - 10000x10000")
	}

	gridData := make([][]int, h)
	for i := 0; i < h; i++ {
		fmt.Printf("R%d: ", i+1)
		if !scanner.Scan() {
			return 0, 0, nil, fmt.Errorf("not enough grid lines")
		}
		line := strings.TrimSpace(scanner.Text())
		if len(line) != w {
			return 0, 0, nil, fmt.Errorf("line should be equal to Width")
		}
		row := make([]int, w)
		for j := 0; j < w; j++ {
			switch line[j] {
			case '#':
				row[j] = grid.Live
			case '.':
				row[j] = grid.Dead
			default:
				return 0, 0, nil, fmt.Errorf("invalid character")
			}
		}
		gridData[i] = row
	}

	return h, w, gridData, nil
}
