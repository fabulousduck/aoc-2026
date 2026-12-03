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

	currentRune := rune('r')
	ans := 0
	for i := 0; i < len(in); i++ {
		ans += dist(currentRune, rune(in[i]))
		currentRune = rune(in[i])
	}

	fmt.Printf("ans: %d\n", ans)
}

func dist(curr rune, tar rune) int {
	rmap := map[rune]int{
		'r': 1,
		'o': 2,
		'y': 3,
		'g': 4,
		'b': 5,
		'v': 6,
	}

	if rmap[curr] > rmap[tar] {
		fmt.Printf("%c%d>%c%d dist: %d\n", curr, rmap[curr], tar, rmap[tar], (6-rmap[curr])+rmap[tar])
		return (6 - rmap[curr]) + rmap[tar]
	} else if rmap[curr] < rmap[tar] {
		fmt.Printf("%c%d<%c%d dist: %d\n", curr, rmap[curr], tar, rmap[tar], rmap[tar]-rmap[curr])
		return rmap[tar] - rmap[curr]
	} else {
		fmt.Printf("%c6=%c6 dist 6\n", curr, tar)
		return 6
	}
}
