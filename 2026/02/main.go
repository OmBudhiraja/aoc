package main

import (
	"fmt"
	"strings"

	"github.com/ombudhiraja/aoc/2026/utils"
)

var waypoints = map[string]int{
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
}

func part1(program []string) {
	var totalDistance int
	cur := "r"

	waypointsLen := len(waypoints)

	for _, ins := range program {
		now := waypoints[ins]

		distance := (now-waypoints[cur]+waypointsLen-1)%waypointsLen + 1

		if distance == 0 {
			distance = waypointsLen
		}

		totalDistance += distance
		cur = ins
	}

	fmt.Println("Part 1:")
	fmt.Println("Result:", totalDistance)
}
