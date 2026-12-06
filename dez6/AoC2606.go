package main

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// Node represents a node in the linked list
type Node struct {
	Numbers []int // Slice to hold the numbers in the line
	Left,Right,Top,Bottom    *Node // Pointer to the next node
}

// LinkedList represents the linked list
type LinkedList struct {
	Head *Node // Pointer to the first node
}

// AddNode appends a new node to the linked list
func (ll *LinkedList) AddNode(numbers []int) {
	newNode := &Node{Numbers: numbers}
	if ll.Head == nil {
		ll.Head = newNode
	} else {
		current := ll.Head
		for current.Next != nil {
			current = current.Next
		}
		current.Next = newNode
	}
}

// Display prints the linked list
func (ll *LinkedList) Display() {
	current := ll.Head
	for current != nil {
		fmt.Println(current.Numbers)
		current = current.Next
	}
}

func (ll *LinkedList) Traverse() {
	current := ll.Head
	for current != nil {

	}
	current = current.Next
}

func removeOne(ns []int, maskIx int) []int {
	nreduced := make([]int, len(ns)-1)
	rix := 0
	for i := 0; i < len(ns); i++ {
		if i != maskIx {
			nreduced[rix] = ns[i]
			rix = rix + 1
		}
	}
	return nreduced
}

func checkOneLine(ns []int) bool {
	diff := 0
	r := true
	goingUp := false
	goingDown := false
	if ns[1] > ns[0] {
		goingUp = true
		goingDown = false
	} else if ns[0] > ns[1] {
		goingUp = false
		goingDown = true
	}

	for i := 0; i < (len(ns) - 1); i++ {
		diff = int(math.Abs(float64(ns[i+1]) - float64(ns[i])))
		if (diff < 1) || (diff > 3) {
			r = false
			break
		} else {
			if goingUp && (ns[i+1] < ns[i]) {
				r = false
				break
			} else {
				if goingDown && ns[i+1] > ns[i] {
					r = false
					break
				}
			}
		}
		fmt.Println(i, ns[i], ns[i+1])
	}
	return r
}

func (ll *LinkedList) checkSafe() int {
	current := ll.Head
	sr := 0
	for current != nil {
		if checkOneLine(current.Numbers) {
			sr = sr + 1
		}
		//fmt.Println(checkOneLine(current.Numbers))
		current = current.Next
	}
	return sr
}

func (ll *LinkedList) checkMasked() int {
	current := ll.Head
	sr := 0
	for current != nil {
		if checkOneLine(current.Numbers) {
			sr = sr + 1
		} else {
			for i := 0; i < len(current.Numbers); i++ {
				if checkOneLine(removeOne(current.Numbers, i)) {
					sr = sr + 1
					break
				}
			}
		}
		//fmt.Println(checkOneLine(current.Numbers))
		current = current.Next
	}
	return sr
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
	safeReports = 0

	// Initialize the linked list
	ll := &LinkedList{}

	// Read lines from the file
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		// Parse the line into a slice of integers
		numbers := parseLine(line)
		// Add the slice as a node in the linked list
		ll.AddNode(numbers)
	}

	if err := scanner.Err(); err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		return
	}

	// Display the linked list
	ll.Display()
	//safeReports = ll.checkSafe()
	//fmt.Println("safe = ", safeReports)
	safeReports = ll.checkMasked()
	fmt.Println("masked = ", safeReports)
}

func parseLine(line string) []int {
	var numbers []int
	fields := strings.Fields(line) // Split line into fields (space-separated)
	for _, field := range fields {
		num, err := strconv.Atoi(field) // Convert each field to an integer
		if err != nil {
			fmt.Println("Error parsing number:", err)
			continue
		}
		numbers = append(numbers, num)
	}
	return numbers
}
