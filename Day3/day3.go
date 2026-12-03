package Day3

import (
	"AOC2026/Utils"
	"fmt"
)

const day = 3
const title = "--- Day 3: Foggy Forest ---\n"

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
	n, m := len(lines), len(lines[0])
	trees := make(map[[2]int]bool)
	for i, line := range lines {
		for j, char := range line {
			if char == '#' {
				trees[[2]int{i, j}] = true
			}
		}
	}
	ans := 0
	for i := range n {
		for j := range m {
			if !trees[[2]int{i, j}] {
				continue
			}
			for k := 1; i+k < n && j+k < m; k++ {
				if trees[[2]int{i, j + k}] && trees[[2]int{i + k, j}] && trees[[2]int{i + k, j + k}] {
					ans += 1
				}
			}
		}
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
