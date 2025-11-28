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
	totalDampenedSafeReports := 0
	for scanner.Scan() {
		reportLine := scanner.Text()
		report := convertToInt(strings.Split(reportLine, " "))
		if testReport(report) {
			totalSafeReports++
		}
		if testReportWithDampener(report) {
			totalDampenedSafeReports++
		}
	}
	fmt.Printf("# of safe reports: %d\n", totalSafeReports)
	fmt.Printf("# of safe reports with the ProblemDampener: %d\n", totalDampenedSafeReports)
}

func testReportWithDampener(report []int) bool {
	i := 0
	sign := report[1] - report[0]
	for i < len(report)-1 {
		diff := report[i+1] - report[i]
		if abs(diff) < 1 || abs(diff) > 3 || sign*diff < 0 {
			if i == 0 {
				test1 := remove(report, i)
				isValid := testReport(test1)
				if isValid {
					return isValid
				}
				test2 := remove(report, i+1)
				isValid = isValid || testReport(test2)
				return isValid
			} else {
				test1 := remove(report, i-1)
				isValid := testReport(test1)
				test2 := remove(report, i)
				isValid = isValid || testReport(test2)
				test3 := remove(report, i+1)
				isValid = isValid || testReport(test3)
				return isValid
			}
		}
		i++
	}
	return true
}

func remove(a []int, i int) []int {
	ret := make([]int, len(a)-1)
	copy(ret, a)
	ret = ret[:i]
	return append(ret, a[i+1:]...)
}

func testReport(report []int) bool {
	i := 0
	j := 1
	sign := report[1] - report[0]
	for j < len(report) {
		diff := report[j] - report[i]
		if abs(diff) < 1 || abs(diff) > 3 || sign*diff < 0 {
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
