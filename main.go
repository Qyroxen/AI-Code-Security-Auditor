package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type Finding struct {
	Severity string
	Rule     string
	Line     int
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: code-security-auditor <file>")
		return
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()
	var findings []Finding
	scanner := bufio.NewScanner(f)
	ln := 0
	for scanner.Scan() {
		ln++
		line := scanner.Text()
		lower := strings.ToLower(line)
		if strings.Contains(lower, "password") && strings.Contains(lower, "=") {
			findings = append(findings, Finding{"HIGH", "hardcoded-password", ln})
		}
		if strings.Contains(lower, "eval(") || strings.Contains(lower, "exec(") {
			findings = append(findings, Finding{"CRITICAL", "code-injection", ln})
		}
		if strings.Contains(lower, "http://") && !strings.Contains(lower, "https://") {
			findings = append(findings, Finding{"MEDIUM", "insecure-http", ln})
		}
		if strings.Contains(lower, "todo") || strings.Contains(lower, "fixme") {
			findings = append(findings, Finding{"LOW", "todo-comment", ln})
		}
	}
	fmt.Printf("Security Audit Report\n")
	fmt.Printf("====================\n")
	fmt.Printf("File scanned: %s (%d lines)\n", os.Args[1], ln)
	fmt.Printf("Findings: %d\n\n", len(findings))
	for _, f := range findings {
		fmt.Printf("  [%-8s] Line %3d: %s\n", f.Severity, f.Line, f.Rule)
	}
}