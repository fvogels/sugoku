package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

var (
	groups [9][9][20]Position
)

func init() {
	for y := range 9 {
		for x := range 9 {
			i := 0

			for y2 := range 9 {
				for x2 := range 9 {
					if x != x2 || y != y2 {
						if x == x2 || y == y2 || (x/3 == x2/3 && y/3 == y2/3) {
							groups[y][x][i] = Position{X: x2, Y: y2}
							i++
						}
					}
				}
			}
		}
	}
}

type Position struct {
	X int
	Y int
}

type Cell struct {
	Members [9]bool
	Size    int
	Fixed   int
}

func (cell *Cell) Fill() {
	for i := range 9 {
		cell.Members[i] = true
	}

	cell.Size = 9
	cell.Fixed = -1
}

func (cell *Cell) Add(n int) {
	if !cell.Members[n] {
		cell.Members[n] = true
		cell.Size++
	}
}

func (cell *Cell) Remove(n int) bool {
	if cell.Fixed != -1 {
		// If the cell is already fixed, we can't remove the fixed value
		return cell.Fixed != n
	}

	if cell.Members[n] {
		if cell.Size == 1 {
			// We can't have 0 candidates left
			return false
		}

		cell.Members[n] = false
		cell.Size--
	}

	return true
}

func (cell *Cell) Fix(n int) {
	cell.Fixed = n
}

func (cell *Cell) Unfix() {
	cell.Fixed = -1
}

func (cell *Cell) GetFixedValue() (bool, int) {
	if cell.Fixed == -1 {
		panic("cell must be fixed")
	}

	if cell.Size == 1 {
		for v := range 9 {
			if cell.Members[v] {
				return true, v
			}
		}

		panic("bug in Cell")
	} else {
		return false, 0
	}
}

type SudokuGrid struct {
	Cells [9][9]Cell
}

func NewSudokuGrid() SudokuGrid {
	grid := SudokuGrid{}

	for y := range 9 {
		for x := range 9 {
			grid.Cells[y][x].Fill()
		}
	}

	return grid
}

func (grid *SudokuGrid) FindLeastUncertain() (Position, bool) {
	bestX := 0
	bestY := 0
	bestN := 10
	found := false

	for y := range 9 {
		for x := range 9 {
			cell := &grid.Cells[y][x]

			if cell.Fixed == -1 && cell.Size < bestN {
				bestX = x
				bestY = y
				bestN = cell.Size
				found = true
			}
		}
	}

	return Position{X: bestX, Y: bestY}, found
}

func (grid *SudokuGrid) Set(position Position, value int) bool {
	grid.Cells[position.Y][position.X].Fix(value)

	for _, p := range groups[position.Y][position.X] {
		if !grid.Cells[p.Y][p.X].Remove(value) {
			return false
		}
	}

	return true
}

func (grid *SudokuGrid) CountFixed() int {
	count := 0

	for y := range 9 {
		for x := range 9 {
			if grid.Cells[y][x].Fixed != -1 {
				count++
			}
		}
	}

	return count
}

func (grid *SudokuGrid) Solve() bool {
	leastUncertainPosition, found := grid.FindLeastUncertain()
	if !found {
		return true
	}

	leastUncertainCell := &grid.Cells[leastUncertainPosition.Y][leastUncertainPosition.X]
	groupPositions := groups[leastUncertainPosition.Y][leastUncertainPosition.X]

	for attempt := range 9 {
		if leastUncertainCell.Members[attempt] {
			var oldValues [20]bool

			for i, gp := range groupPositions {
				oldValues[i] = grid.Cells[gp.Y][gp.X].Members[attempt]
			}

			leastUncertainCell.Fix(attempt)
			isValid := true

			for _, gp := range groupPositions {
				if !grid.Cells[gp.Y][gp.X].Remove(attempt) {
					isValid = false
					break
				}
			}

			if isValid {
				if grid.Solve() {
					return true
				}
			}

			leastUncertainCell.Unfix()
			for i, gp := range groupPositions {
				grid.Cells[gp.Y][gp.X].Members[attempt] = oldValues[i]
			}
		}
	}

	return false
}

func (grid *SudokuGrid) Strings() [9]string {
	result := [9]string{}

	for y := range 9 {
		builder := strings.Builder{}

		for x := range 9 {
			cell := &grid.Cells[y][x]

			if cell.Fixed != -1 {
				builder.WriteRune(rune('1' + cell.Fixed))
			} else {
				builder.WriteRune('.')
			}
		}

		result[y] = builder.String()
	}

	return result
}

func ParseGrid(lines []string) SudokuGrid {
	result := NewSudokuGrid()

	for y := range 9 {
		row := []rune(lines[y])

		for x := range 9 {
			if row[x] != '.' {
				value := int(row[x]-'0') - 1
				if !result.Set(Position{X: x, Y: y}, value) {
					panic("failed to parse")
				}
			}
		}
	}

	return result
}

var (
	extreme = []string{
		"6.798....",
		"8....794.",
		"5.....7..",
		".......94",
		".4...6357",
		"369......",
		"...37.26.",
		"...4...81",
		"...56...3",
	}

	empty = []string{
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
		".........",
	}
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	scanner := bufio.NewScanner(reader)
	scanner.Split(bufio.ScanLines)

	lines := []string{}
	for scanner.Scan() {
		line := scanner.Text()
		lines = append(lines, line)
	}

	grid := ParseGrid(lines)

	result := grid.Solve()

	if !result {
		fmt.Println("Failed to solve")
	}

	for _, row := range grid.Strings() {
		fmt.Println(row)
	}
}
