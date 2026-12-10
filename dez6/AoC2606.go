package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)
type Point struct{ R, C int }

func parseLine(line string) (int, int, []int) {
	// 1. Split by comma first: e.g. ["762-818", "1393", "133"]
	parts := strings.Split(line, ",")

	// 2. Parse the initial "start-end" range from parts[0]
	bounds := strings.Split(parts[0], "-")
	start, _ := strconv.Atoi(bounds[0])
	end, _ := strconv.Atoi(bounds[1])

	// 3. Parse any remaining comma-separated numbers (0 or more)
	var extras []int
	for _, p := range parts[1:] {
		val, _ := strconv.Atoi(p)
		extras = append(extras, val)
	}

	return start, end, extras
}

func buildGrid() [][]int {
	// 1. Parse into an undirected adjacency list
	adj := make(map[int][]int)
	addEdge := func(a, b int) {
		adj[a] = append(adj[a], b)
		adj[b] = append(adj[b], a)
	}
    file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
	}
	defer file.Close()


	// Read lines from the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "-")
		u, _ := strconv.Atoi(parts[0])
		for _, vStr := range strings.Split(parts[1], ",") {
			v, _ := strconv.Atoi(vStr)
			addEdge(u, v)
		}
	}

	// 2. Find any corner (degree == 2) to act as (0, 0)
	var startCorner int
	for node, neighbors := range adj {
		if len(neighbors) == 2 {
			startCorner = node
			break
		}
	}

	pos := make(map[int]Point)
	visited := make(map[int]bool)

	place := func(node, r, c int) {
		pos[node] = Point{r, c}
		visited[node] = true
	}

	// 3. Build Row 0 from startCorner to the next corner
	place(startCorner, 0, 0)
	curr := adj[startCorner][0] // Pick either neighbor as (0, 1)
	col := 1
	for {
		place(curr, 0, col)
		if len(adj[curr]) == 2 { // Reached the top-right corner!
			break
		}
		// Find next unvisited border node (degree 2 or 3)
		for _, nxt := range adj[curr] {
			if !visited[nxt] && len(adj[nxt]) <= 3 {
				curr = nxt
				col++
				break
			}
		}
	}

	cols := col + 1
	rows := len(adj) / cols

	// 4. Fill rows 1 .. rows-1 directly downward from the row above
	grid := make([][]int, rows)
	for r := range grid {
		grid[r] = make([]int, cols)
	}
	for node, p := range pos {
		grid[p.R][p.C] = node
	}

	for r := 0; r < rows-1; r++ {
		for c := 0; c < cols; c++ {
			above := grid[r][c]
			for _, nxt := range adj[above] {
				if !visited[nxt] {
					place(nxt, r+1, c)
					grid[r+1][c] = nxt
					break
				}
			}
		}
	}

	return grid
}


var safeReports int

func main() {
	// Open the input file
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()
	grid := buildGrid()
	for r, row := range grid {
		for c, _ := range row {
			if ((grid[r][c] == 1) ||
			    (grid[r][c] == 2) ||
				(grid[r][c]) == 3) {
			      fmt.Printf("id=%4d, r=%4d, c=%4d r'=%4d, c'=%4d\n", grid[r][c], r, c, (60-r), (66-c))
				}
			if (grid[r][c] == 2026) {
			      fmt.Printf("id=%4d, r=%4d, c=%4d r'=%4d, c'=%4d\n", grid[r][c], r, c, (60-r), (66-c))
			}
			//fmt.Println(row,"||||",len(row))
		}
	}
	fmt.Println(len(grid))
	fmt.Println(grid[(len(grid) - 1)/2][(len(grid) - 1)/2])
}
