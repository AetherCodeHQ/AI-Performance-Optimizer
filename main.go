package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: perf-optimizer <source-file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	scanner := bufio.NewScanner(f)
	ln := 0
	issues := []string{}
	for scanner.Scan() {
		ln++
		line := scanner.Text()
		if strings.Contains(line, "fmt.Println") && strings.Contains(line, "for") {
			issues = append(issues, fmt.Sprintf("Line %d: fmt.Println inside loop (use buffer)", ln))
		}
		if strings.Contains(line, "strings.Contains") && strings.Contains(line, "if") {
			issues = append(issues, fmt.Sprintf("Line %d: strings.Contains in conditional (consider map lookup)", ln))
		}
		if strings.Contains(line, "append(") && strings.Contains(line, "for") {
			issues = append(issues, fmt.Sprintf("Line %d: append in loop (pre-allocate slice)", ln))
		}
		if strings.Contains(line, "json.Marshal") && strings.Contains(line, "for") {
			issues = append(issues, fmt.Sprintf("Line %d: json.Marshal in loop (batch serialize)", ln))
		}
	}
	fmt.Println("Performance Optimizer")
	fmt.Println("=====================")
	fmt.Printf("Scanned %d lines\n", ln)
	fmt.Printf("Issues found: %d\n\n", len(issues))
	for _, i := range issues {
		fmt.Printf("  -> %s\n", i)
	}
}