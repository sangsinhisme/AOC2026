package Day5

import (
	"AOC2026/Utils"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const day = 5
const title = "--- Day 5: Rhythmic Factory ---\n"

func oct(value int) string {
	result := ""
	for value > 0 {
		odd := value % 8
		result = strconv.Itoa(odd) + result
		value = value / 8
	}
	return result
}

func bksp(value int) string {
	return strconv.Itoa(value / 10)
}
func press(rawValue string, rawButton string) string {
	value, _ := strconv.Atoi(rawValue)
	if rawButton == "[oct]" {
		return oct(value)
	}
	if rawButton == "[bksp]" {
		return bksp(value)
	}

	addRe := regexp.MustCompile(`^\[(\d+)]$`)
	mulRe := regexp.MustCompile(`^\[\*(\d+)]$`)
	divRe := regexp.MustCompile(`^\[/(\d+)]$`)
	convRe := regexp.MustCompile(`^\[(\d+)->(\d+)]$`)
	if m := addRe.FindStringSubmatch(rawButton); m != nil {
		a, _ := strconv.Atoi(m[1])
		return strconv.Itoa(value*10 + a)
	}
	if m := mulRe.FindStringSubmatch(rawButton); m != nil {
		a, _ := strconv.Atoi(m[1])
		return strconv.Itoa(value * a)
	}
	if m := divRe.FindStringSubmatch(rawButton); m != nil {
		a, _ := strconv.Atoi(m[1])
		return strconv.Itoa(value / a)
	}
	if m := convRe.FindStringSubmatch(rawButton); m != nil {
		return strings.ReplaceAll(rawValue, m[1], m[2])
	}

	fmt.Println("Can not execute this button")
	return ""
}

func combination(presses []string, maxLength int) [][]string {
	var result [][]string
	var backtrack func(curr []string)
	backtrack = func(curr []string) {
		result = append(result, curr)
		if len(curr) == maxLength {
			return
		}
		for _, p := range presses {
			backtrack(append(curr, p))
		}
	}
	backtrack([]string{})
	return result
}

func solvePart1(rawInput []string) (map[string]bool, int) {
	visited := make(map[string]bool)
	comb := combination(rawInput, 3)

	// tracking result
	track := make(map[int]string)
	for _, cals := range comb {
		value := "0"

		for _, cal := range cals {
			value = press(value, cal)
		}
		visited[value] = true

		// tracking, remove it later
		conv, _ := strconv.Atoi(value)
		track[conv] = strings.Join(cals, "")
	}

	// tracking
	keys := slices.Sorted(maps.Keys(track))
	for _, key := range keys {
		fmt.Printf("%d: %s\n", key, track[key])
	}

	ans := 0
	for value := range visited {
		conv, _ := strconv.Atoi(value)
		ans += conv
	}
	return visited, ans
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
	rawInput := strings.Split(lines[0], " ")
	_, ans := solvePart1(rawInput)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 1, ans)
	}
}

func solvePart2(rawInput []string, maxLength int) int {
	seen, _ := solvePart1(rawInput)
	comb := combination(rawInput, 1)
	queue := Utils.NewQueue()
	ans := 0
	for value := range seen {
		queue.Push(value)
		n, _ := strconv.Atoi(value)
		ans += n
	}
	for queue.Length() > 0 {
		curr := queue.Pop().(string)
		for _, cals := range comb {
			next := curr
			for _, cal := range cals {
				next = press(next, cal)
				if len(next) > maxLength {
					break
				}
			}
			if len(next) > maxLength || seen[next] {
				continue
			}
			seen[next] = true
			value, _ := strconv.Atoi(next)
			ans += value
			queue.Push(next)
		}
	}
	return ans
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
	rawInput := strings.Split(lines[0], " ")
	ans := solvePart2(rawInput, 4)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
