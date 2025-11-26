package main

import (
	"fmt"
	"aoc/2024/days"
)

func main() {
	fmt.Println("Welcome to ruuffian's Advent of Code 2024!")
	printBanner()
	printBanner()
	fmt.Println("Starting day 1...")
	days.Day1("inputs/1.txt")
	printBanner()
	fmt.Println("Starting day 2...")
	days.Day2("inputs/2.txt")
}

func printBanner() { fmt.Println("******************************") }
