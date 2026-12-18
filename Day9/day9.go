package Day9

import (
	"AOC2026/Utils"
	"fmt"
)

const day = 9
const title = "--- Day 9: Peaceful Parlor ---\n"

func deduce(spaces map[int32]bool, blockMove map[int32]map[int32]bool) int32 {
	for move, allows := range blockMove {
		match := true
		for space := range spaces {
			if !allows[space] {
				match = false
				break
			}
		}
		if match {
			return move
		}
	}
	fmt.Println("Can not find possible move!")
	return '.'
}

func possibleMove(graph [][]int32, n, m int) {
	allowMoves := map[int32]map[int32]bool{
		'F': {
			'U': false,
			'L': false,
			'R': true,
			'D': true,
		},
		'7': {
			'U': false,
			'R': false,
			'L': true,
			'D': true,
		},
		'L': {
			'D': false,
			'L': false,
			'R': true,
			'U': true,
		},
		'J': {
			'D': false,
			'R': false,
			'L': true,
			'U': true,
		},
		'-': {
			'U': false,
			'D': false,
			'L': true,
			'R': true,
		},
		'|': {
			'L': false,
			'R': false,
			'U': true,
			'D': true,
		},
		'#': {
			'U': false,
			'D': false,
			'L': false,
			'R': false,
		},
	}
	moves := map[int32][2]int{
		'U': {-1, 0},
		'D': {1, 0},
		'L': {0, -1},
		'R': {0, 1},
	}
	moveTargetPOV := map[int32]int32{
		'U': 'D',
		'D': 'U',
		'L': 'R',
		'R': 'L',
	}
	for changed := true; changed; {
		changed = false
		for i := range graph {
			for j := range graph[0] {
				if graph[i][j] == '.' {
					allows := map[int32]bool{}
					forces := map[int32]bool{}
					for move, coord := range moves {
						nextI, nextJ := i+coord[0], j+coord[1]
						if nextI >= 0 && nextI < n && nextJ >= 0 && nextJ < m {
							if allow := allowMoves[graph[nextI][nextJ]]; allow != nil {
								if !allow[moveTargetPOV[move]] {
									continue
								}
								forces[move] = true
							}
							allows[move] = true
						}
					}
					if len(forces) == 2 {
						changed = true
						graph[i][j] = deduce(forces, allowMoves)
					} else if len(allows) == 2 {
						changed = true
						graph[i][j] = deduce(allows, allowMoves)
					}
				}
			}
		}
	}
}

func microseconds(graph [][]int32) int {
	costBase := map[int32]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}
	cost := 0
	for i := range graph {
		for j := range graph[0] {
			if baseCode := costBase[graph[i][j]]; baseCode != 0 {
				cost += (1 + i + j*1000) * baseCode
			}
		}
	}
	return cost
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
	n := len(lines)
	m := len(lines[0])
	graph := make([][]int32, n)
	for i := range n {
		graph[i] = make([]int32, m)
	}
	for i, line := range lines {
		for j, char := range line {
			graph[i][j] = char
		}
	}
	possibleMove(graph, n, m)
	ans := microseconds(graph)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 1, ans)
	}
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
	ans := len(lines)
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, ans)
	}
}
