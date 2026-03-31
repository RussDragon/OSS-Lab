package common

import (
	"bufio"
	"os"
	"strings"
)

func ExtractWindow(filePath string, centerLine int, window int) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	start := max(0, centerLine-1-window)
	end := min(len(lines), centerLine+window)
	return strings.Join(lines[start:end], "\n"), nil
}

func ExtractFullFile(filePath string) (string, error) {
	f, err := os.ReadFile(filePath)
	if err != nil {
		return "", err
	}
	return string(f), nil
}

func ExtractLinesExact(filePath string, startLine, endLine int) (string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var lines []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if err := scanner.Err(); err != nil {
		return "", err
	}

	start := max(0, startLine-1)
	end := min(len(lines), endLine)
	return strings.Join(lines[start:end], "\n"), nil
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
