package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	wdp, _ := os.Getwd()
	path := filepath.Join(wdp, "in.txt")
	dat, err := os.ReadFile(path)

	if err != nil {
		fmt.Println(err)
	}

	in := string(dat)
	// solveP1(in)
	solveP2(in)
}

func solveP2(in string) {
	entryCounts := make(map[rune]int)
	distanceMap := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
	distanceToRuneMap := map[int]rune{
		1: 'r',
		2: 'o',
		3: 'y',
		4: 'g',
		5: 'b',
		6: 'v',
	}

	for _, k := range in {
		if _, ok := entryCounts[k]; !ok {
			entryCounts[k] = 1
		} else {
			entryCounts[k]++
		}
	}

	ans := 0
	current := 'r'
	for i := 0; i < len(in); i++ {
		entryCounts[current]--
		nextRune, dist := pickHighestNextDist(current, entryCounts, distanceMap, distanceToRuneMap)
		ans += dist
		current = nextRune
	}

	fmt.Printf("\nans: %d\n", ans)
}

func getPrev(itrMapping map[int]rune, rtiMapping map[rune]int, current rune) rune {
	if current == 'r' {
		return 'v'
	} else {
		return itrMapping[rtiMapping[current]-1]
	}
}

func pickHighestNextDist(current rune, possibleEntries map[rune]int, rtiMapping map[rune]int, itrMapping map[int]rune) (rune, int) {
	// if we can pick itself, thats the furthest
	if possibleEntries[current] != 0 {
		return current, 6
		// if not, then we need to rotate backward over the mapping to find the next furthest
	} else {
		tmpCurrent := current
		for {
			prev := getPrev(itrMapping, rtiMapping, tmpCurrent)
			if val, ok := possibleEntries[prev]; ok && val > 0 {
				return prev, dist(current, prev, rtiMapping)
			}
			if prev == current {
				return current, 6
			}
			tmpCurrent = prev
		}
	}
}

func solveP1(in string) {
	mapping := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}
	currentRune := rune('r')
	ans := 0
	for i := 0; i < len(in); i++ {
		ans += dist(currentRune, rune(in[i]), mapping)
		currentRune = rune(in[i])
	}

	fmt.Printf("ans: %d\n", ans)
}

func dist(curr rune, tar rune, mapping map[rune]int) int {

	if mapping[curr] > mapping[tar] {
		return (6 - mapping[curr]) + mapping[tar]
	} else if mapping[curr] < mapping[tar] {
		return mapping[tar] - mapping[curr]
	} else {
		return 6
	}
}
