package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var pStart, pLength int
var pSeed string

var stack []rune

func printStack() {
	for i := range(stack) {
		fmt.Printf("%c",stack[i])
	}
	fmt.Printf("\n")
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
						pStart, _ = strconv.Atoi(val)
						fmt.Println(pStart)
//						pStart = pStart + 100000000000000
//						fmt.Print("pStart corrected= %d\n", pStart)
					case "Password length":
						pLength, _ = strconv.Atoi(val)
						fmt.Println(pLength)
				}
        }
		for _ , ch := range(pSeed) {
			stack = append(stack, ch)
		}
// Pop from stack
//	val := stack[len(stack)-1]
//	stack = stack[:len(stack)-1]
	printStack()
	seedLen := len(stack)
	for i := 0; i < len(stack); i++ {
		fmt.Println(i)
		for j := 2*i; j >=i; j-- {
			ix := j
          stack = append(stack, stack[ix])
		}
    	printStack()
   		if (len(stack) > 5*(pLength + pStart + seedLen)) { break}
	}

	// Check if empty
	if len(stack) == 0 {
		fmt.Println("Stack is empty")
	}

	fmt.Printf("Password is: ")
	for i := pStart-1; i < (pStart + pLength-1); i++ {
		fmt.Printf("%c", stack[i])
	}

//	fmt.Printf("\n\nseed=%s, start=%4d, length=%4d\n", pSeed, pStart, pLength)
//	printStack()
}