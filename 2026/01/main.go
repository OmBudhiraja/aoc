package main

import (
	"fmt"
	"sort"

	"github.com/ombudhiraja/aoc/2026/utils"
)

type Frequency struct {
	Id    int
	Count int
}

func main() {
	lines := utils.Lines()

	frequencies := getSortedFrequencies(lines)

	part1(frequencies)
	part2(frequencies)
}

func getSortedFrequencies(lines []string) []Frequency {
	counts := make(map[int]int)

	for _, id := range lines {
		counts[utils.MustAtoi(id)]++
	}

	var frequencies []Frequency

	for id, count := range counts {
		frequencies = append(frequencies, Frequency{Id: id, Count: count})
	}

	sort.Slice(frequencies, func(i, j int) bool {
		return frequencies[i].Count > frequencies[j].Count
	})

	return frequencies
}

func part1(frequencies []Frequency) {

	mostA, mostB, mostC := frequencies[0].Id, frequencies[1].Id, frequencies[2].Id

	fmt.Println("Part 1:")
	fmt.Println(mostA, mostB, mostC)

	fmt.Println("Result:", mostA*mostB*mostC)
}

func part2(frequencies []Frequency) {
	leastA, leastB, leastC := frequencies[len(frequencies)-1].Id, frequencies[len(frequencies)-2].Id, frequencies[len(frequencies)-3].Id

	fmt.Println("Part 2:")
	fmt.Println(leastA, leastB, leastC)

	fmt.Println("Result:", leastA*leastB*leastC)
}
