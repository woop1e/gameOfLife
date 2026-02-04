package grid

const (
	Dead = 0
	Live = 1
)

func LiveCells(board [][]int) bool {
	for i := 0; i < len(board); i++ {
		for j := 0; j < len(board[0]); j++ {
			if board[i][j] == Live {
				return true
			}
		}
	}
	return false
}

func CountLiveNeighbors(grid [][]int, r, c int, portal bool) int {
	rows := len(grid)
	cols := len(grid[0])
	count := 0

	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			nr := r + dr
			nc := c + dc

			if portal {
				// Wrap around
				nr = (nr + rows) % rows
				nc = (nc + cols) % cols
				if grid[nr][nc] == Live {
					count++
				}
			} else {
				// Normal edges
				if nr >= 0 && nr < rows && nc >= 0 && nc < cols {
					if grid[nr][nc] == Live {
						count++
					}
				}
			}
		}
	}
	return count
}

func NextGeneration(grid [][]int, portal bool, footprints [][]bool) [][]int {
	rows := len(grid)
	cols := len(grid[0])
	next := make([][]int, rows)
	for i := range next {
		next[i] = make([]int, cols)
	}

	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			n := CountLiveNeighbors(grid, r, c, portal)

			if grid[r][c] == Live {
				// Mark footprint
				if footprints != nil {
					footprints[r][c] = true
				}

				if n < 2 || n > 3 {
					next[r][c] = Dead
				} else {
					next[r][c] = Live
				}
			} else {
				if n == 3 {
					next[r][c] = Live
				} else {
					next[r][c] = Dead
				}
			}
		}
	}
	return next
}