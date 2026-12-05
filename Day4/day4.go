package Day4

import (
	"AOC2026/Utils"
	"fmt"
	"maps"
	"math/bits"
	"slices"
)

const day = 4
const title = "--- Day 4: Perilous Pier ---\n"

func equalBar(barcode string, target map[int]rune, n int) bool {
	m := len(target)
	currBarcode := ""
	for range (n - 1) + m {
		currBarcode = currBarcode + barcode
		for i := 0; i <= len(currBarcode)-m-1; i++ {
			found := true
			for index, code := range target {
				if i+index >= len(currBarcode) || rune(currBarcode[i+index]) != code {
					found = false
					break
				}
			}
			if found {
				return true
			}
		}
	}
	return false
}

func generateCode(colors []rune, n int) []string {
	k := len(colors)
	if n < k || k == 0 {
		return nil
	}
	var result []string
	curr := make([]rune, n)
	targetMark := (1 << k) - 1 //bitsets for all color mark to 1
	var backtrack func(pos int, mark int)
	backtrack = func(pos int, mark int) {
		if pos == n {
			if mark == targetMark {
				result = append(result, string(curr))
			}
			return
		}
		missingCount := k - bits.OnesCount(uint(mark))
		remainingSlots := n - pos
		if remainingSlots < missingCount {
			return
		}
		for i, c := range colors {
			curr[pos] = c
			backtrack(pos+1, mark|1<<i)
		}
	}
	backtrack(0, 0)
	return result
}

func bruteforce(barcode string) string {
	colorMap := make(map[int]rune)
	colorsOnly := make(map[rune]bool)
	for i, char := range barcode {
		if char != '?' {
			colorMap[i] = char
			colorsOnly[char] = true
		}
	}
	if len(colorMap) == 0 {
		return "?"
	}
	colors := slices.Collect(maps.Keys(colorsOnly))
	n := len(barcode)
	for i := range n + 1 {
		codes := generateCode(colors, i)
		for _, code := range codes {
			if equalBar(code, colorMap, n) {
				fmt.Printf("Found pattern barcode '%s' using: '%s' length %d\n", barcode, code, len(code))
				return code
			}
		}
	}
	fmt.Printf("Not found optimist result for %s\n", barcode)
	return barcode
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
	ans := 0
	for _, barcode := range lines {
		target := bruteforce(barcode)
		ans += len(target)
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 1, ans)
	}
}

func goodBarcode(barcode string, n int) bool {
	codePattern := make([]rune, n)
	for i, char := range barcode {
		if char == '?' {
			continue
		}
		if codePattern[i%n] != 0 {
			if codePattern[i%n] != char {
				return false
			}
		}
		if codePattern[i%n] == 0 {
			codePattern[i%n] = char
		}
	}
	return true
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
	ans := 0
	barcode := ""
	for _, line := range lines {
		barcode = barcode + line
	}
	for i := range len(barcode) {
		if goodBarcode(barcode, i+1) {
			fmt.Printf("Found %s with length %d\n", barcode, i+1)
			ans = i + 1
			break
		}
	}
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
