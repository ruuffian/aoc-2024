package days

import (
	"aoc/2024/input"
	"bufio"
	"fmt"
	"strconv"
	"strings"
)

func Day2(filename string) {
	f, closeFn := input.OpenFile(filename)
	defer closeFn()
	scanner := bufio.NewScanner(f)
	totalSafeReports := 0
	for scanner.Scan() {
		reportLine := scanner.Text()
		report := convertToInt(strings.Split(reportLine, " "))
		if testReport(report) {
			totalSafeReports++
		}
	}
	fmt.Printf("# of safe reports: %d\n", totalSafeReports)
}

func testReport(report []int) bool {
	i := 0
	j := 1
	sign := report[1] - report[0]
	for j < len(report) {
		diff := report[j] - report[i]
		if abs(diff) < 1 || abs(diff) > 3 {
			return false
		}
		if sign*diff < 0 {
			return false
		}
		i++
		j++
	}
	return true
}

func convertToInt(a []string) []int {
	out := make([]int, len(a))
	for i, v := range a {
		j, err := strconv.Atoi(v)
		if err != nil {
			fmt.Println("Failed to convert string to int...")
			panic(err)
		}
		out[i] = j
	}
	return out
}
