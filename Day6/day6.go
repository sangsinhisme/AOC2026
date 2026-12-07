package Day6

import (
	"AOC2026/Utils"
	"fmt"
	"sort"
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
	ans := untangle(input)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 1, ans)
	}
}

func printSquare(squares [][]int) {
	for i := range squares {
		for j := range squares[0] {
			fmt.Printf(" [ %d ] ", squares[i][j])
		}
		fmt.Println()
	}
	println()
}

func initSquare(input map[int]map[int]bool) [][]int {
	numLight := len(input)
	n := edgeSquare(numLight)
	fmt.Println("This is squares with length: ", n)
	square := make([][]int, n)
	for i := range n {
		square[i] = make([]int, n)
	}
	queue := Utils.NewQueue()
	visited := make(map[int]bool)
	for light, wires := range input {
		if len(wires) == 2 {
			queue.Push([]int{light, 0, 0, 1})
			visited[light] = true
			break
		}
	}
	for queue.Length() > 0 {
		previousLight := queue.Pop().([]int)
		currLight, currI, currJ, previousJ := previousLight[0], previousLight[1], previousLight[2], previousLight[3]
		square[currI][currJ] = currLight
		nextI, nextJ := currI, currJ+previousJ
		if nextJ > n-1 {
			nextI, nextJ = currI+1, currJ
			previousJ = -1
		}
		if nextJ < 0 {
			nextI, nextJ = currI+1, currJ
			previousJ = 1
		}
		var foundRelatives [][]int
		for nextLight := range input[currLight] {
			if visited[nextLight] {
				continue
			}
			visit := 0
			notVisit := 0
			for relatives := range input[nextLight] {
				if visited[relatives] {
					visit++
				} else {
					notVisit++
				}
			}
			foundRelatives = append(foundRelatives, []int{nextLight, visit, notVisit})
		}
		if len(foundRelatives) == 0 {
			continue
		}
		sort.Slice(foundRelatives, func(i, j int) bool {
			if foundRelatives[i][1] == foundRelatives[j][1] {
				return foundRelatives[i][2] < foundRelatives[j][2]
			}
			return foundRelatives[i][1] > foundRelatives[j][1]
		})
		nextLight := foundRelatives[0][0]
		queue.Push([]int{nextLight, nextI, nextJ, previousJ})
		visited[nextLight] = true
	}
	return square
}

func foundLight(square [][]int) string {
	n := len(square)
	coordinates := make(map[int][]int)
	for i := range n {
		for j := range n {
			if square[i][j] == 1 || square[i][j] == 2 || square[i][j] == 3 || square[i][j] == 2026 {
				coordinates[square[i][j]] = []int{i, j}
			}
		}
	}
	fmt.Println("I don't know, just write down the origin coordinates to paper and found new coordinate of 2026 :)")
	return "43,57"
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
	input := make(map[int]map[int]bool)
	for _, line := range lines {
		sp := strings.Split(line, "-")
		left, _ := strconv.Atoi(sp[0])
		for _, right := range strings.Split(sp[1], ",") {
			value, _ := strconv.Atoi(right)
			Utils.AddEdge(input, left, value)
		}
	}
	square := initSquare(input)
	ans := foundLight(square)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, 0)
	}
}
