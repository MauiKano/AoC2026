package main

import (
	"bufio"
        "cmp"
	"fmt"
	"os"
        "strconv"
        "slices"
)

type Entry struct {
	Key   int
	Value int
}

var (
   ix1, ix2, ix3, ix4, ix5, ix6 int = 0, 0, 0, 0, 0, 0
)


// parseLine converts a string of digits into a slice of integers
func parseLine(line string) int {
    if len(line) < 2 {
        fmt.Println("invalid line:", line)
        return 0
    }

    numStr := line[0:]      // rest: number string

    n, err := strconv.Atoi(numStr)
    if err != nil {
        fmt.Println("invalid number:", err)
        return 0
    }
    return n
}

func main() {
	// Open the input file
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	data := make(map[int]int)
        num := 0

	// Read lines from the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		num = parseLine(line)
                data[num]++
	}
        // 1. Move map entries into a slice of structs
	entries := make([]Entry, 0, len(data))
	for k, v := range data {
		entries = append(entries, Entry{Key: k, Value: v})
	}

	// 2. Sort by Value ascending (99, 500, 1200)
	slices.SortFunc(entries, func(a, b Entry) int {
		return cmp.Compare(a.Value, b.Value) // Swap a and b for descending
	})

	// 3. Print sorted results
	for _, e := range entries {
		fmt.Printf("Key: %d, Value: %d\n", e.Key, e.Value)
	}
        ix1 = entries[len(entries) - 1].Key
        ix2 = entries[len(entries) - 2].Key
        ix3 = entries[len(entries) - 3].Key
        ix4 = entries[0].Key
        ix5 = entries[1].Key
        ix6 = entries[2].Key

        fmt.Printf("prod1=%4d prod2=%4d\n",ix1*ix2*ix3, ix4*ix5*ix6)

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}
}
