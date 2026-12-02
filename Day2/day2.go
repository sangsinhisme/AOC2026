package Day2

import (
	"AOC2026/Utils"
	"fmt"
)

const day = 2
const title = "--- Day 2: Fulminating Farmland ---\n"

func Part1(submit bool) {
	lines, err := Utils.ReadFileLines(fmt.Sprintf("Day%v/sample.txt", day))
	if submit {
		lines, err = Utils.ReadFileLines(fmt.Sprintf("Day%v/input.txt", day))
		if err != nil {
			fmt.Println("Input not already fetch today")
			Utils.ReadInput(day)
		}
		lines, err = Utils.ReadFileLines(fmt.Sprintf("Day%v/input.txt", day))
	}
	color := map[int32]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}
	ans := 0
	curr := 0
	for _, char := range lines[0] {
		nextMove := color[char]
		cost := (nextMove - curr + 6) % 6
		if cost == 0 {
			cost = 6
		}
		curr, ans = nextMove, ans+cost
		fmt.Printf("Go to %s cost %d\n", string(rune(char)), cost)
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 1, ans)
	}
}

func Part2(submit bool) {
	lines, err := Utils.ReadFileLines(fmt.Sprintf("Day%v/sample.txt", day))
	if submit {
		lines, err = Utils.ReadFileLines(fmt.Sprintf("Day%v/input.txt", day))
		if err != nil {
			fmt.Println("Input not already fetch today")
			Utils.ReadInput(day)
		}
		lines, err = Utils.ReadFileLines(fmt.Sprintf("Day%v/input.txt", day))
	}
	freq := make(map[int32]int)
	for _, char := range lines[0] {
		freq[char] += 1
	}
	colors := "rvbgyo"
	ans, odd := 0, 0
	for _, color := range colors {
		if freq[color] == 0 {
			odd += 1
			continue
		}
		ans += freq[color]*6 - odd
		odd = 1
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
