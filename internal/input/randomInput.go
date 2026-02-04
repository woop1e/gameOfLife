package input

import (
	"crunch03/internal/grid"
	"fmt"
	"math/rand"
	"strconv"
	"strings"
)

func RandomInput(s string) (int, int, [][]int, error) {
	parts := strings.Split(strings.ToLower(s), "x")
	if len(parts) != 2 {
		return 0, 0, nil, fmt.Errorf("first line should contain 2 integers, hight, width")
	}

	h, err := strconv.Atoi(parts[1])
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid hight : %v", err)
	}
	w, err := strconv.Atoi(parts[0])
	if err != nil {
		return 0, 0, nil, fmt.Errorf("invalid width : %v", err)
	}

	if h < 3 || w < 3 {
		return 0, 0, nil, fmt.Errorf("invalid grid size. Minimum grid size - 3x3")
	}

	g := GenerateGrid(h, w)
	return h, w, g, nil
}

func GenerateGrid(h, w int) [][]int {
	g := make([][]int, h)
	for r := 0; r < h; r++ {
		g[r] = make([]int, w)
		for c := 0; c < w; c++ {
			if rand.Intn(2) == 1 {
				g[r][c] = grid.Live
			} else {
				g[r][c] = grid.Dead
			}
		}
	}
	return g
}
