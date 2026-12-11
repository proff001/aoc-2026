package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func isPartOfGridSquares(parsedMap [][]string, y, x int) int {
	squares := 0

	for i := 1; i < len(parsedMap[y])-x; i++ {
		if (y + i) >= len(parsedMap) {
			break
		}

		if parsedMap[y+i][x] == "#" && parsedMap[y][x+i] == "#" && parsedMap[y+i][x+i] == "#" {
			// fmt.Printf("Found square TL: %d.%d, BR: %d.%d\n", x, y, x+i, y+i)
			// fmt.Println(parsedMap[y+i][x], parsedMap[y][x+i], parsedMap[y+i][x+i])
			squares++
		}
	}

	return squares
}

func isPartOfRotatedSquares(parsedMap [][]string, y, x int) int {
	squares := 0

	return squares
}

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	r := bufio.NewReader(file)
	resultA := 0
	resultB := 0

	parsedMap := make([][]string, 0)

	for {
		lineBytes, _, err := r.ReadLine()
		if err != nil {
			break
		}

		row := strings.Split(string(lineBytes), "")
		parsedMap = append(parsedMap, row)
	}

	for y, row := range parsedMap {
		if y == len(parsedMap)-1 {
			break
		}

		for x, str := range row {
			if str != "#" || x == len(row)-1 {
				continue
			}

			foundGridSquares := isPartOfGridSquares(parsedMap, y, x)
			foundRotatedSquares := isPartOfRotatedSquares(parsedMap, y, x)

			resultA += foundGridSquares
			resultB += foundGridSquares + foundRotatedSquares
		}
	}

	fmt.Printf("Result A: %d\n", resultA)
	fmt.Printf("Result B: %d\n", resultB)
}
