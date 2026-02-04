package input

import (
	"bufio"
	"crunch03/internal/grid"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func FileInput(filename string) (int, int, [][]int, error) {
	file, err := os.Open(filename)
	if err != nil {
		return 0, 0, nil, fmt.Errorf("cannot open file: %v", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	if !scanner.Scan() {
		return 0, 0, nil, fmt.Errorf("file is empty")
	}

	first := strings.TrimSpace(scanner.Text())
	parts := strings.Fields(first)
	if len(parts) != 2 {
		return 0, 0, nil, fmt.Errorf("first line should contain 2 integers, height and width")
	}

	h, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid height: %v", err)
	}
	w, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid width: %v", err)
	}

	if h < 3 || w < 3 {
		return 0, 0, nil, fmt.Errorf("invalid grid size. Minimum grid size - 3x3")
	}

	gridData := make([][]int, h)
	for i := 0; i < h; i++ {
		if !scanner.Scan() {
			return 0, 0, nil, fmt.Errorf("not enough grid lines")
		}
		line := strings.TrimSpace(scanner.Text())
		if len(line) != w {
			return 0, 0, nil, fmt.Errorf("line should be equal to width")
		}
		row := make([]int, w)
		for j := 0; j < w; j++ {
			if line[j] == '#' {
				row[j] = grid.Live
			} else if line[j] == '.' {
				row[j] = grid.Dead
			} else {
				return 0, 0, nil, fmt.Errorf("invalid character")
			}
		}
		gridData[i] = row
	}

	return h, w, gridData, nil
}