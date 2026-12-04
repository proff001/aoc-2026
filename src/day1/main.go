package main

import (
	"bufio"
	"cmp"
	"fmt"
	"os"
	"slices"
	"strconv"
)

type Container struct {
	id    int
	count int
}

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	r := bufio.NewReader(file)
	resultA := 0
	resultB := 0

	records := make([]Container, 999)

	for {
		lineBytes, _, err := r.ReadLine()
		if err != nil {
			break
		}

		id, err := strconv.Atoi(string(lineBytes))
		if err != nil {
			fmt.Println("Something went wrong while parsing line input to number:", err)
			break
		}

		if records[id].id == 0 {
			records[id].id = id
		}

		records[id].count++
	}

	records = slices.DeleteFunc(records, func(c Container) bool {
		return c.id == 0
	})

	slices.SortFunc(records, func(a, b Container) int {
		return cmp.Compare(b.count, a.count)
	})

	resultA = records[0].id * records[1].id * records[2].id
	resultB = records[len(records)-1].id * records[len(records)-2].id * records[len(records)-3].id

	fmt.Printf("Result A: %d\n", resultA)
	fmt.Printf("Result B: %d\n", resultB)
}
