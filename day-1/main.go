package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

func main() {
	wdp, _ := os.Getwd()
	path := filepath.Join(wdp, "in.txt")
	dat, err := os.ReadFile(path)

	if err != nil {
		fmt.Println(err)
	}

	in := string(dat)
	boxes := make(map[string]int)

	for _, inp := range strings.Split(in, "\n") {
		_, ok := boxes[inp]
		if ok {
			boxes[inp]++
		} else {
			boxes[inp] = 1
		}
	}
	na := make([]int, 2000)
	for _, v := range boxes {
		na = append(na, v)
	}

	slices.Sort(na)

	n1, n2, n3 := na[len(na)-1], na[len(na)-2], na[len(na)-3]
	fmt.Printf("%d, %d, %d\n", n1, n2, n3)

	c1, c2, c3 := 0, 0, 0

	for k, v := range boxes {
		if v == n1 && c1 == 0 {
			cv, _ := strconv.Atoi(k)
			c1 = cv
			continue
		}
		if v == n2 && c2 == 0 {
			cv, _ := strconv.Atoi(k)
			c2 = cv
			continue
		}
		if v == n3 && c3 == 0 {
			cv, _ := strconv.Atoi(k)
			c3 = cv
			continue
		}
	}

	fmt.Printf("%d, %d, %d, ans := %d\n", c1, c2, c3, c1*c2*c3)
}
