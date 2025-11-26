package days

import (
	"aoc/2024/input"
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func Day1(filename string) {
	f, closeFn := input.OpenFile(filename)
	defer closeFn()
	scanner := bufio.NewScanner(f)
	lhs := []int{}
	rhs := []int{}
	for scanner.Scan() {
		line := scanner.Text()
		values := strings.Split(line, "   ")
		lhsVal, err := strconv.Atoi(values[0])
		if err != nil {
			panic(err)
		}
		rhsVal, err := strconv.Atoi(values[1])
		if err != nil {
			panic(err)
		}
		lhs = append(lhs, lhsVal)
		rhs = append(rhs, rhsVal)
	}
	// Part 2
	similarity := measureSimilarity(lhs, rhs)
	// Part 1
	lhs = sort(lhs)
	rhs = sort(rhs)
	distance := measureDistance(lhs, rhs)

	fmt.Printf("Distance between both lists: %d\n", distance)
	fmt.Printf("Similarity score: %d\n", similarity)
}

func measureSimilarity(a []int, b []int) int {
	cache := make(map[int]int, len(a))
	totalScore := 0
	for _, v := range a {
		score, ok := cache[v]
		if ok {
			totalScore += score
		} else {
			score := v * count(b, v)
			totalScore += score
			cache[v] = score
		}
	}
	return totalScore
}

func count(a []int, t int) int {
	count := 0
	for _, v := range a {
		if v == t {
			count++
		}
	}
	return count
}

func measureDistance(lhs []int, rhs []int) int {
	distance := 0
	for i := range lhs {
		distance += abs(lhs[i] - rhs[i])
	}
	return distance
}

func abs(x int) int {
	if x < 0 {
		return -x
	} else {
		return x
	}
}

func sort(lst []int) []int {
	if len(lst) == 1 {
		return lst
	}
	pivot := len(lst) / 2
	lhs := lst[:pivot]
	rhs := lst[pivot:]
	return merge(sort(lhs), sort(rhs))
}

func merge(a []int, b []int) []int {
	output := make([]int, len(a)+len(b))
	i := 0
	j := 0
	for i < len(a) && j < len(b) {
		if a[i] <= b[j] {
			output[i+j] = a[i]
			i++
		} else {
			output[i+j] = b[j]
			j++
		}
	}
	for i < len(a) {
		output[i+j] = a[i]
		i++
	}
	for j < len(b) {
		output[i+j] = b[j]
		j++
	}
	return output
}
