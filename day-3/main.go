package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	wdp, _ := os.Getwd()
	path := filepath.Join(wdp, "in.txt")
	dat, err := os.ReadFile(path)

	if err != nil {
		fmt.Println(err)
	}

	in := string(dat)
	solveP2(in)
}

// walk diagonally, down from each tree.
// If we find another tree, check if the other two corners exist
func solveP1(in string) {
	grid := makeGrid(in)
	ans := 0
	for rowIdx, row := range grid {
		for colIdx, plot := range row {
			if plot == "#" {
				ans += walkGrid(colIdx, rowIdx, grid)
			}
		}
	}
	fmt.Printf("ans: %d\n", ans)
}

// I hate math man
// walk the entire quad bottom right of the tree and see if theres another tree
// if there is, its the top right corner of our square
// calculate the rotation and check the corrsponding bottom left and right
// We do it this way because otherwise we can miss straight squares
func solveP2(in string) {
	grid := makeGrid(in)
	ans := 0
	for rowIdx, row := range grid {
		for colIdx, plot := range row {
			if plot == "#" {
				ans += walkQuad(colIdx, rowIdx, grid)
			}
		}
	}

	fmt.Printf("ans: %d\n", ans)
}

func walkQuad(startx, starty int, grid [][]string) int {
	squaresFound := 0

	for y := starty; y < len(grid); y++ {
		for x := startx + 1; x < len(grid[y]); x++ {
			if grid[y][x] == "#" && canMakeSquare(startx, starty, x, y, grid) {
				squaresFound++
			}
		}
	}

	return squaresFound
}

func canMakeSquare(startx, starty, topRightX, topRightY int, grid [][]string) bool {
	dx := topRightX - startx
	dy := topRightY - starty
	bottomLeftX, bottomLeftY := startx-dy, starty+dx
	bottomRightX, bottomRightY := topRightX-dy, topRightY+dx

	va := inBounds(bottomLeftX, bottomLeftY, grid)
	vb := inBounds(bottomRightX, bottomRightY, grid)
	vc := va && grid[bottomLeftY][bottomLeftX] == "#"
	vd := vb && grid[bottomRightY][bottomRightX] == "#"
	return va && vb && vc && vd
}

func walkGrid(startx, starty int, grid [][]string) int {
	currx, curry, squaresFound := startx, starty, 0
	for inBounds(currx+1, curry+1, grid) {
		currx += 1
		curry += 1
		if grid[curry][currx] == "#" && grid[starty][currx] == "#" && grid[curry][startx] == "#" {
			squaresFound += 1
		}
	}

	return squaresFound
}

func inBounds(x, y int, grid [][]string) bool {
	return x >= 0 && x < len(grid[0]) && y >= 0 && y < len(grid)
}

func makeGrid(in string) [][]string {
	charRows := strings.Split(in, "\n")
	gridRows := make([][]string, 0, len(charRows))
	for _, charRow := range charRows {
		gridRows = append(gridRows, strings.Split(charRow, ""))
	}
	return gridRows
}
