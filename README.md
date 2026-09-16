# Tetris Optimizer

A command-line Go program that packs a list of tetrominoes into the smallest
possible square. Each accepted input piece is preserved in its supplied
orientation; the solver uses backtracking to find a non-overlapping placement.

## Requirements

- Go 1.26.2 or a compatible Go release

## Quick start

Run the supplied program with a file containing tetromino definitions:

```bash
go run . path/to/pieces.txt
```

Or build a reusable executable:

```bash
go build -o tetris-optimizer .
./tetris-optimizer path/to/pieces.txt
```

Run the test suite with:

```bash
go test ./...
```

> If your environment does not permit Go to write to its default build cache,
> point `GOCACHE` to a writable directory, for example:
>
> ```bash
> GOCACHE=/tmp/go-build go test ./...
> ```

## Input format

The input contains one or more 4 by 4 tetromino grids. Use `#` for a filled
cell and `.` for an empty cell. Every piece must contain exactly four `#` cells
that are connected horizontally or vertically. Separate consecutive grids with
exactly one blank line. The final grid may end with or without a trailing blank
line.

At most 26 pieces are accepted because output pieces are labelled `A` through
`Z`.

Example (`sample.txt`):

```text
....
.##.
.##.
....

####
....
....
....
```

Invalid inputs include grids with the wrong dimensions, characters other than
`.` and `#`, a piece with anything other than four filled cells, disconnected
cells, missing pieces, or extra blank separator lines.

## Output

The program prints the smallest square it can construct. Dots represent unused
cells; each tetromino is represented by its input-order label (`A`, then `B`,
and so on). For example, a single square piece produces:

```text
AA
AA
```

If the command is called without exactly one file path, the file cannot be
read, or the input is invalid, it writes `ERROR` to standard error.

## How it works

1. The parser reads and validates the 4 by 4 input grids.
2. Each tetromino is normalized to its top-left occupied cell.
3. The solver starts at the smallest square whose area could hold every piece.
4. A depth-first backtracking search tries each valid position; when no layout
   fits, it increases the square size and retries.

The program translates pieces but does not rotate or reflect them. As with any
backtracking solver, larger or difficult input sets can take longer to solve.

## Project layout

```text
.
├── main.go              # CLI entry point
├── parser/              # File splitting and input validation
├── tetromino/           # Tetromino parsing, normalization, and formatting
├── solver/              # Minimal-square backtracking solver
├── sample.txt           # Place for a sample input file
└── go.mod               # Module definition
```

## Development

Keep changes formatted and tested before committing:

```bash
gofmt -w main.go parser/*.go solver/*.go tetromino/*.go
go test ./...
```

The repository currently has no declared license. Add one before distributing
or reusing the project under specific terms.
