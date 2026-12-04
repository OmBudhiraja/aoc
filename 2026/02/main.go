package main

import (
	"fmt"
	"strings"

	"github.com/ombudhiraja/aoc/2026/utils"
)

var waypoints = []string{"r", "o", "y", "g", "b", "v"}

var waypointsDist = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func main() {
	line := utils.Lines()[0]
	program := strings.Split(line, "")

	part1(program)
	part2(program)
}

func computeDistance(program []string) int {
	var totalDistance int
	cur := waypoints[0]

	waypointsLen := len(waypoints)

	for _, ins := range program {
		now := waypointsDist[ins]

		distance := (now-waypointsDist[cur]+waypointsLen-1)%waypointsLen + 1

		if distance == 0 {
			distance = waypointsLen
		}

		totalDistance += distance
		cur = ins
	}

	return totalDistance
}

func part1(program []string) {
	distance := computeDistance(program)
	fmt.Println("Part 1:")
	fmt.Println("Result:", distance)
}

func part2(program []string) {
	count := make(map[string]int)

	for _, ins := range program {
		count[ins]++
	}

	// start with all first waypoint
	newprogram := strings.Repeat(waypoints[0], count[waypoints[0]])

	for i := len(waypoints) - 1; i >= 1; i-- {
		color := waypoints[i]
		newprogram += strings.Repeat(color, count[color])
	}

	distance := computeDistance(strings.Split(newprogram, ""))

	fmt.Println("Part 2:")
	fmt.Println("Result:", distance)
}
