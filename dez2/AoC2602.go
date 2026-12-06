package main

import (
	"bufio"
//        "cmp"
	"fmt"
	"os"
//        "strconv"
//        "slices"
)

var (
	steps = 0
	previous = 0
	inc = 0
    line   []byte
	colorIndex = map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func findNext(index int) int {
	ix := -1 // Use -1 so you know if no valid color was found
	maxInc := 0
    if (index == 0) { 
		previous = 0
	} else {
		previous = colorIndex[line[index - 1]]
	}
	for i := index ; i < len(line); i++ {
		// 1. Skip characters you've already "muted" / marked as used
		targetVal, ok := colorIndex[line[i]]
		if !ok {
			continue
		}

		inc := targetVal - previous
		if inc <= 0 {
			inc += 6
		}
		if inc > maxInc {
			maxInc = inc
			ix = i
		}
	}

	// 2. Mutate the chosen character in place (visible to the caller!)
	if ix != -1 {
		tc := line[index]
		line[index] = line[ix]
		line[ix] = tc
	}
	fmt.Printf("max=%4d ix=%4d Line %s \n", maxInc, ix ,line)

	return maxInc
}


func parseLine(line []byte) {
	for i := 0; i < len(line); i++ {
		ch := line[i] // type is byte (uint8)
		switch ch {
		case 'r' :
			// previous r (0) => step + 6
			// orevuiys o (1) => stip + 5
			// previous y (2) => step + 4
			// previous g (3) => step + 3
			    inc = 0 - previous
				if inc <= 0 { inc = inc +6 }
				previous = 0
		case 'o' :
			// previous r (0) => step +1
			// previous o (1) => step +6
			//previous v (2) => step +5
			    inc = 1 - previous
				if inc <= 0 { inc = inc +6 }
				previous = 1
		case 'y' :
			// previous r (0) => step +2
			// previous o (1) => step +1
			    inc = 2 - previous
				if inc <= 0 { inc = inc +6 }
				previous = 2
		case 'g' :
			    inc = 3 - previous
				if inc <= 0 { inc = inc +6 }
				previous = 3
		case 'b' :
			    inc = 4 - previous
				if inc <= 0 { inc = inc +6 }
				previous = 4
		case 'v' :
			    inc = 5 - previous
				if inc <= 0 { inc = inc +6 }
				previous = 5
		}
		steps = steps + inc
		fmt.Printf("r: inc=%4d step=%4d\n", inc, steps)
	}
}



func main() {
	// Open the input file
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Read lines from the file
	scanner := bufio.NewScanner(file)
	if scanner.Scan() {
	    line = []byte(scanner.Text())
        parseLine(line)
		fmt.Printf("Line %s \n", line)
		fmt.Printf("Steps Part 1 %4d \n", steps)
		steps = 0
		for i := 0; i < len(line); i++ {
		   steps = steps + findNext(i)
		}
		fmt.Printf("Steps Part 2 %4d \n", steps)
	}
	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}
}
