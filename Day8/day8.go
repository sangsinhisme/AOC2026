package Day8

import (
	"AOC2026/Utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

const day = 8
const title = "--- Day 8: Word Pass ---\n"

func genPassword(seed string, start, end int) string {
	pointer := 0
	for len(seed) < start+end {
		slicePointer := []byte(seed[pointer : pointer*2+1])
		slices.Reverse(slicePointer)
		seed = seed + string(slicePointer)
		pointer++
	}
	return seed[start-1 : start+end-1]
}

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
	seed := strings.Split(lines[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	end, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])
	fmt.Printf("Seed: %s, start %d, end %d\n", seed, start, end)
	ans := genPassword(seed, start, end)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.SubmitString(day, 1, ans)
	}
}

func foundN(seed string, n int) uint8 {
	if n <= len(seed) {
		return seed[n-1]
	}
	i := len(seed)
	pointer := 0
	for i < n {
		pointer += 1
		i += pointer
	}
	targetPoint := pointer + i - n
	return foundN(seed, targetPoint)
}

func Part2(submit bool) {
	lines, errLine := Utils.ReadFileLines(fmt.Sprintf("Day%v/sample.txt", day))
	if submit {
		lines, errLine = Utils.ReadFileLines(fmt.Sprintf("Day%v/input.txt", day))
		if errLine != nil {
			fmt.Println("Input not already fetch today")
			Utils.ReadInput(day)
		}
		lines, errLine = Utils.ReadFileLines(fmt.Sprintf("Day%v/input.txt", day))
	}
	seed := strings.Split(lines[0], ": ")[1]
	start, _ := strconv.Atoi(strings.Split(lines[1], ": ")[1])
	end, _ := strconv.Atoi(strings.Split(lines[2], ": ")[1])
	start = start + 100000000000000
	ans := ""
	for i := range end {
		ans = ans + string(foundN(seed, start+i))
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.SubmitString(day, 2, ans)
	}
}
