package Day6

import (
	"AOC2026/Utils"
	"fmt"
	"strconv"
	"strings"
)

const day = 6
const title = "--- Day 6: Obscured Airfield ---\n"

func edgeSquare(n int) int {
	total := 0
	i := 0
	for {
		if total == n || i > 100 {
			return i
		}
		i++
		total = (i*2 - 1) + total
	}
}

func untangle(input map[int]map[int]bool) int {
	n := len(input)
	queue := Utils.NewQueue()
	visited := make(map[int]bool)
	for light, wires := range input {
		if len(wires) == 2 {
			queue.Push(light)
			visited[light] = true
		}
	}
	i := 0
	for queue.Length() > 0 {
		curr := queue.Pop().(int)
		i++
		if i == n {
			return curr
		}
		for light := range input[curr] {
			if !visited[light] {
				visited[light] = true
				queue.Push(light)
			}
		}
	}
	return 0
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
	input := make(map[int]map[int]bool)
	for _, line := range lines {
		sp := strings.Split(line, "-")
		left, _ := strconv.Atoi(sp[0])
		for _, right := range strings.Split(sp[1], ",") {
			value, _ := strconv.Atoi(right)
			Utils.AddEdge(input, left, value)
		}
	}
	fmt.Println("This is squares with length: ", edgeSquare(len(input)))
	ans := untangle(input)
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
	ans := len(lines)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
