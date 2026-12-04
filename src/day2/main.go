package main

import (
	"bufio"
	"fmt"
	"os"
)

var waypoints = map[string]int{"r": 1, "o": 2, "y": 3, "g": 4, "b": 5, "v": 6}
var currentWaypoint = "r"

func getDistance(position, destination int) int {
	if destination == position {
		return 6
	} else if destination > position {
		return destination - position
	} else {
		beforeWrap := 6 - position
		return destination + beforeWrap
	}
}

var operations = map[string]int{"r": 0, "o": 0, "y": 0, "g": 0, "b": 0, "v": 0}

func doOperation(waypoint string) int {
	totalDistance := 0

	if waypoint != currentWaypoint {
		totalDistance += getDistance(waypoints[currentWaypoint], waypoints[waypoint])
		currentWaypoint = waypoint
		operations[waypoint]--
	}

	totalDistance += 6 * operations[waypoint]

	return totalDistance
}

func main() {
	file, _ := os.Open("input.txt")
	defer file.Close()

	r := bufio.NewReader(file)
	resultA := 0
	resultB := 0

	for {
		lineBytes, _, err := r.ReadLine()
		if err != nil {
			break
		}

		line := string(lineBytes)

		for _, c := range line {
			operations[string(c)]++

			resultA += getDistance(waypoints[currentWaypoint], waypoints[string(c)])
			currentWaypoint = string(c)
		}
	}

	currentWaypoint = "r"
	if operations["r"] != 0 {
		resultB += doOperation("r")
	}
	if operations["v"] != 0 {
		resultB += doOperation("v")
	}
	if operations["b"] != 0 {
		resultB += doOperation("b")
	}
	if operations["g"] != 0 {
		resultB += doOperation("g")
	}
	if operations["y"] != 0 {
		resultB += doOperation("y")
	}
	if operations["o"] != 0 {
		resultB += doOperation("o")
	}

	fmt.Printf("Result A: %d\n", resultA)
	fmt.Printf("Result B: %d\n", resultB)
}
