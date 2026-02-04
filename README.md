# Game of Life — Console Simulator

Console implementation of Conway's Game of Life in Go.

## Description

Classic Game of Life simulation with ASCII/Unicode output and the following features:

1. Configurable input grid (read from stdin, file, or generated randomly)
2. Input validation (grid size minimums, allowed symbols)
3. Proper Game of Life rules implementation (underpopulation, survival, overpopulation, reproduction)
4. Animation loop with configurable delay
5. Display options: live cell (`×`) and dead cell (`·`)
6. Flags handling: `--help`, `--verbose`, `--delay-ms`, and bonus flags (file input, random generation, portal edges, fullscreen, footprints, colored)

## Installation and run

1. Clone the repository or download the archive.

```bash
git clone <repository-url>
cd crunch03/cmd/crunch03
go run main.go [flags]
```

Or build and run the binary:

```bash
go build -o crunch03 ./cmd/crunch03
./crunch03 [flags]
```

## Input format

The program reads a grid representing the initial state from `stdin` (or from a file when `--file` is used). The accepted symbols are:

* `#` — alive cell (input).
* `.` — dead cell.

When displayed, the program uses:

* `×` — alive cell (display)
* `·` — dead cell (display)

### Example input (stdin):

```
4 4
....
.#..
.##.
....
```

Where the first line is `n m` (height and width), followed by `n` lines of `m` characters.

## Rules & Behaviour

1. Live cell with fewer than 2 live neighbors: dies (underpopulation).
2. Live cell with 2 or 3 live neighbors: lives on.
3. Live cell with more than 3 live neighbors: dies (overpopulation).
4. Dead cell with exactly 3 live neighbors: becomes a live cell (reproduction).

Program runs until there are no living cells left. Minimum grid size is `3x3`. If the input is invalid (wrong size, invalid symbols, too small), the program exits with an error message `Error: invalid input.`

If flags conflict, the **first** valid flag takes precedence. If an unknown flag is passed, the program prints an understandable error and exits.

## Flags

```
--help             : Show help and exit
--verbose          : Display simulation information at the top of each tick (Tick, Grid size, Live cells, DelayMs)
--delay-ms=NUMBER  : Animation delay in milliseconds (default: 2500)
--file=PATH        : Read initial grid from a file
--edges-portal     : Enable portal edges (wrap-around / toroidal grid)
--random=WxH       : Generate a random grid of width W and height H (format: 5x5)
--fullscreen       : Fit grid to terminal size (pad or cut as necessary at launch time)
--footprints       : Leave traces of visited cells (displayed as `∘`)
--colored          : Add color to live cells and traces (works with footprints)
```

Notes:

1. `--help` prints usage and implemented flags and exits. Example usage is shown in the `--help` section.
2. `--verbose` shows: tick number, grid size, live cells count, DelayMs before the grid for each tick.
3. `--delay-ms` accepts an integer in milliseconds. If omitted, defaults to `2500`.

## Project structure

```
crunch03/
├── README.md
├── go.mod
├── cmd/
│   └── crunch03/
│       ├── input.txt        # example input (optional)
│       └── main.go          # entry point, flag parsing, main loop
├── internal/
│   ├── display/
│   │   └── display.go      # console rendering and conversion (# -> ×, . -> ·)
│   ├── flags/
│   │   └── flags.go        # flag parsing helpers
│   ├── grid/
│   │   └── grid.go         # grid representation and Game of Life logic
│   ├── input/
│   │   ├── randomInput.go  # random map generator
│   │   └── userInput.go    # reading stdin / file input
│   └── usage/
│       └── usage.go        # --help text and usage output
```

## Key functions (high-level)

1. `main()` — program entry point; parses flags, selects input source, validates grid, and runs the simulation loop.
2. `grid.Step()` / equivalent — compute the next generation according to Game of Life rules.
3. `grid.CountNeighbors(x, y)` — count alive neighbors (with optional portal edges behavior).
4. `display.Render(matrix, options)` — create a printable representation using `×` and `·` (and optionally footprints/colored output).
5. `input.ReadFromStdin()` / `input.ReadFromFile(path)` — read `n m` and the following `n` lines and validate symbols.
6. `input.Random(W, H)` — produce a random initial matrix for `--random`.
7. `flags.Parse()` — parse CLI flags and return a configuration object.
8. `usage.PrintHelp()` — print help text and exit.

## Examples

### 1) Basic run (stdin)

```
go run main.go
4 4
....
.#..
.##.
....
```

Initial Output:

```
· · · ·
· × · ·
· × × ·
· · · ·
```

After one tick:

```
· · · ·
· × × ·
· × × ·
· · · ·
```

### 2) Invalid input (too small)

```
go run main.go
2 2
..
..
```

Output:

```
Error: invalid input.
```

### 3) Verbose mode

```
go run main.go --verbose
6 6
......
..##..
.##...
..##..
..##..
......
```

Top-of-tick information (example):

```
Tick: 1
Grid Size: 6x6
Live Cells: 8
DelayMs: 2500ms

· · · · · ·
· · × × · ·
· × × · · ·
· · × × · ·
· · × × · ·
· · · · · ·
```

### 4) Help

```
go run main.go --help
```

Displays usage and flags.

## Algorithms and implementation notes

1. **Grid representation**: `[][]byte` or `[][]bool` (alive/dead). Input uses `#` and `.`; internal state uses booleans; display maps to `×` and `·`.
2. **Next generation**: compute new grid into a separate buffer to avoid in-place mutation errors. For each cell, count live neighbors and apply rules.
3. **Neighbors counting**: either 8-direction direct neighbors with boundary checks, or wrap coordinates if `--edges-portal` is enabled.
4. **Flood termination**: loop until `liveCount == 0` or other termination condition (e.g., explicit stop). The assignment requires running until no live cells remain.
5. **Verbose**: compute and print tick number, grid size, number of live cells, DelayMs before each rendering.

## Technical details

* Language: Go
* Display characters: `×` (alive), `·` (dead), `∘` (footprint, optional)
* Default delay: 2500 ms
* Flag precedence: first non-conflicting flag wins among conflicting options
* Input validation: check `n >= 3 && m >= 3`, each of the `n` lines has length `m`, and contains only `#` or `.`

## Bonus features implemented (if present)

* `--file=PATH` — read initial grid from file
* `--edges-portal` — toroidal wrapping edges
* `--random=WxH` — random grid generator (format: `5x5`)
* `--fullscreen` — adjust to terminal size on start
* `--footprints` — leave `∘` on previously alive cells
* `--colored` — colored output for live cells and footprints

## Testing

There is an example input file at `cmd/crunch03/input.txt` you can use for quick testing.

To run unit tests (if present):

```bash
go test ./...
```
