package Day7

import (
	"AOC2026/Utils"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const day = 7
const title = "--- Day 7: Lava Flows ---\n"

var (
	bet  = regexp.MustCompile(`^([A-Z]+) is between ([A-Z]+) and ([A-Z]+)$`)
	at   = regexp.MustCompile(`^([A-Z]+) is at (-?\d+),(-?\d+)$`)
	from = regexp.MustCompile(`^([A-Z]+) is ([+-]?\d+),([+-]?\d+) from ([A-Z]+)$`)
)

func extractFlow(point string, input map[string]string, cache map[string][]int) []int {
	if cache[point] != nil {
		return cache[point]
	}

	if m := at.FindStringSubmatch(input[point]); m != nil {
		x, _ := strconv.Atoi(m[3])
		y, _ := strconv.Atoi(m[4])
		cache[point] = []int{x, y}
		return cache[point]
	}

	if m := from.FindStringSubmatch(input[point]); m != nil {
		x, _ := strconv.Atoi(m[3])
		y, _ := strconv.Atoi(m[4])
		p := extractFlow(m[5], input, cache)
		cache[point] = []int{p[0] + x, p[1] + y}
		return cache[point]
	}

	if m := bet.FindStringSubmatch(input[point]); m != nil {
		p1 := extractFlow(m[3], input, cache)
		p2 := extractFlow(m[4], input, cache)
		cache[point] = []int{(p1[0] + p2[0]) / 2, (p1[1] + p2[1]) / 2}
		return cache[point]
	}

	fmt.Println("Can't resolve this point")
	return []int{}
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
	input := make(map[string]string)
	firstLetter := regexp.MustCompile(`([A-Z]+)`)
	for _, line := range lines {
		if m := firstLetter.FindStringSubmatch(line); m != nil {
			input[m[0]] = line
		}
	}
	cors := extractFlow("SHOVEL", input, map[string][]int{})
	ans := fmt.Sprintf("%d,%d", cors[0], cors[1])
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.SubmitString(day, 1, ans)
	}
}

func GaussianEliminate(a [][]float64, b []float64, t int) (float64, error) {
	m := len(a)
	if m == 0 {
		return 0, errors.New("no equations")
	}
	n := len(a[0])
	aug := make([][]float64, m)
	for i := range a {
		aug[i] = make([]float64, n+1)
		copy(aug[i], a[i])
		aug[i][n] = b[i]
	}

	pivotRow := make([]int, n) // pivotRow[col] = row with that column's pivot, -1 if none
	for i := range pivotRow {
		pivotRow[i] = -1
	}

	row := 0
	for col := 0; col < n && row < m; col++ {
		best := row
		for r := row + 1; r < m; r++ {
			if math.Abs(aug[r][col]) > math.Abs(aug[best][col]) {
				best = r
			}
		}
		if math.Abs(aug[best][col]) < 1e-9 {
			continue // skip unknow
		}
		aug[row], aug[best] = aug[best], aug[row]

		p := aug[row][col]
		for c := col; c <= n; c++ {
			aug[row][c] /= p // pivot becomes 1
		}
		for r := 0; r < m; r++ {
			if r == row {
				continue
			}
			f := aug[r][col]
			if f == 0 {
				continue // skipping zero factors keeps sparse input fast
			}
			for c := col; c <= n; c++ {
				aug[r][c] -= f * aug[row][c]
			}
		}
		pivotRow[col] = row
		row++
	}

	for r := row; r < m; r++ {
		if math.Abs(aug[r][n]) > 1e-9 {
			return 0, errors.New("the equations contradict each other")
		}
	}

	r := pivotRow[t]
	if r < 0 {
		return 0, errors.New("skip")
	}
	for c := 0; c < n; c++ {
		if c != t && math.Abs(aug[r][c]) > 1e-9 {
			return 0, fmt.Errorf("this unknown still depends on unknown #%d", c)
		}
	}
	return aug[r][n], nil
}

type Equation struct {
	coef map[int]float64 // unknown index -> coefficient
	rhs  float64
}

func toDense(eqs []Equation, n int) ([][]float64, []float64) {
	a := make([][]float64, n)
	b := make([]float64, n)
	for i, eq := range eqs {
		a[i] = make([]float64, n)
		for j, c := range eq.coef {
			a[i][j] = c
		}
		b[i] = eq.rhs
	}
	return a, b
}

func buildEquations(lines []string) (names []string, eqs [2][]Equation, err error) {
	index := map[string]int{}
	idx := func(name string) int {
		if i, ok := index[name]; ok {
			return i
		}
		index[name] = len(names)
		names = append(names, name)
		return index[name]
	}

	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// += / -= (not =) so a name used twice in one clue still sums correctly.
		coef := map[int]float64{}
		var rhs [2]float64 // right-hand side for the x and y axes

		if m := at.FindStringSubmatch(line); m != nil {
			// m[1]=name  m[2],m[3]=x,y  =>  name = (x, y)
			coef[idx(m[1])] += 1
			rhs, err = pair(m[2], m[3])
		} else if m := from.FindStringSubmatch(line); m != nil {
			// m[1]=A  m[2],m[3]=dx,dy  m[4]=B  =>  A - B = (dx, dy)
			coef[idx(m[1])] += 1
			coef[idx(m[4])] -= 1
			rhs, err = pair(m[2], m[3])
		} else if m := bet.FindStringSubmatch(line); m != nil {
			// m[1]=middle  m[2],m[3]=the two ends  =>  2*middle - end1 - end2 = 0
			coef[idx(m[1])] += 2
			coef[idx(m[2])] -= 1
			coef[idx(m[3])] -= 1
		} else {
			return names, eqs, fmt.Errorf("line %d: cannot parse %q", i+1, line)
		}
		if err != nil {
			return names, eqs, fmt.Errorf("line %d: %w", i+1, err)
		}

		// Both axes share coef: toDense only reads it.
		for k := range eqs {
			eqs[k] = append(eqs[k], Equation{coef, rhs[k]})
		}
	}
	return names, eqs, nil
}

// pair parses two integer strings into an (x, y) pair.
func pair(xs, ys string) ([2]float64, error) {
	x, err := strconv.Atoi(xs)
	if err != nil {
		return [2]float64{}, err
	}
	y, err := strconv.Atoi(ys)
	if err != nil {
		return [2]float64{}, err
	}
	return [2]float64{float64(x), float64(y)}, nil
}

func locate(lines []string, target string) ([2]float64, error) {
	names, eqs, err := buildEquations(lines)
	if err != nil {
		return [2]float64{}, err
	}
	t := slices.Index(names, target)
	if t < 0 {
		return [2]float64{}, fmt.Errorf("no line mentions %s", target)
	}
	var p [2]float64
	for k := 0; k < 2; k++ {
		a, b := toDense(eqs[k], len(names))
		if p[k], err = GaussianEliminate(a, b, t); err != nil {
			return p, fmt.Errorf("%s axis %d: %w", target, k, err)
		}
	}
	return p, nil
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
	x, errorFind := locate(lines, "X")
	if errorFind != nil {
		fmt.Println(errorFind)
	}

	ans := fmt.Sprintf("%d,%d", int(x[0]), int(x[1]))
	fmt.Println(Utils.Yellow + fmt.Sprintf("Answers this part: %v. Let's submit this problem.", ans) + Utils.Reset)
	if submit {
		Utils.Submit(day, 2, 0)
	}
}
