package main

import (
	"fmt"
	"math"
	"bufio"
	"os"
	"strconv"
	"strings"
)

var pStart, pLength int64
var pSt, pLe int
var pSeed string

var stack []rune

func printStack() {
	for i := range(stack) {
		fmt.Printf("%c",stack[i])
	}
	fmt.Printf("\n")
}

// getCharAt finds the character at 0-based index `pos` in O(log N) steps.
func getCharAt(seed string, pos int64) byte {
	L0 := int64(len(seed))

	for pos >= L0 {
		rem := pos - L0
		// Find 1-based step k where L0 + (k-1)*k/2 <= pos < L0 + k*(k+1)/2
		k := int64((1.0 + math.Sqrt(float64(1+8*rem))) / 2.0)

		for L0+(k*(k+1))/2 <= pos {
			k++
		}
		for L0+((k-1)*k)/2 > pos {
			k--
		}

		stepStart := L0 + ((k-1)*k)/2
		offset := pos - stepStart

		// Step k copies slice [k-1 .. 2k-2] in reverse
		pos = (2*k - 2) - offset
	}

	return seed[pos]
}

// getPassword expects a 1-based start position (e.g., 60 for "60th letter").
func getPassword(seed string, start1Based, length int64) string {
	result := make([]byte, length)
	for i := int64(0); i < length; i++ {
		result[i] = getCharAt(seed, (start1Based-1)+i)
	}
	return string(result)
}

func main() {
		// Open the input file
	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	 scanner := bufio.NewScanner(file)
     for scanner.Scan() {
                line := scanner.Text()
				parts := strings.Split(line, ":")
				key := strings.TrimSpace(parts[0])
				val := strings.TrimSpace(parts[1]) // Removes leading/trailing spaces and \r

				fmt.Printf("p0=%s, p1=%s\n", key, val)
				switch  key {
					case "Seed":
						pSeed = val
						fmt.Println(pSeed)
					case "Password start":
						pSt,_ = strconv.Atoi(val)
						pStart = int64(pSt) + int64(100000000000000)
						fmt.Println(pStart)
//						pStart = pStart + 100000000000000
//						fmt.Print("pStart corrected= %d\n", pStart)
					case "Password length":
						pLe, _ = strconv.Atoi(val)
						pLength = int64(pLe)
						fmt.Println(pLength)
				}
        }
		for _ , ch := range(pSeed) {
			stack = append(stack, ch)
		}
	printStack()
	// Quick sanity check against your small example ("abcde"):
	// Step 1..4 produced: "abcdeacbedccaed"
	// Solve for start = 100,000,000,000,000
	fmt.Println("Password:", getPassword(pSeed, pStart, pLength))
}

