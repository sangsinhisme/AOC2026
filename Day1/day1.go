package Day1

import (
	"AOC2026/Utils"
	"cmp"
	"fmt"
	"slices"
	"strconv"
)

const day = 1
const title = "--- Day 1: Dusty Shed ---\n"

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
	freq := make(map[int]int)
	for _, line := range lines {
		elem, _ := strconv.Atoi(line)
		freq[elem] += 1
	}
	arr := make([][2]int, 0, len(freq))
	for k, v := range freq {
		arr = append(arr, [2]int{k, v})
	}
	slices.SortFunc(arr, func(a, b [2]int) int {
		return cmp.Compare(b[1], a[1])
	})
	ans := 1
	for i := range 3 {
		ans = ans * arr[i][0]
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
	freq := make(map[int]int)
	for _, line := range lines {
		elem, _ := strconv.Atoi(line)
		freq[elem] += 1
	}
	arr := make([][2]int, 0, len(freq))
	for k, v := range freq {
		arr = append(arr, [2]int{k, v})
	}
	slices.SortFunc(arr, func(a, b [2]int) int {
		return cmp.Compare(a[1], b[1])
	})
	ans := 1
	for i := range 3 {
		ans = ans * arr[i][0]
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
