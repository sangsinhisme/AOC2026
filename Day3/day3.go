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

func solvePart2(trees map[[2]int]bool, n, m, currI, currJ int) int {
	squares := 0
	for i := range currI + 1 {
		for j := currJ + 1; j < m; j++ {
			if trees[[2]int{i, j}] {
				x, y := i-currI, j-currJ
				if trees[[2]int{currI + y, currJ - x}] && trees[[2]int{currI + x + y, currJ - x + y}] {
					squares += 1
				}
			}
		}
	}
	return squares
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
			ans += solvePart2(trees, n, m, i, j)
		}
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
