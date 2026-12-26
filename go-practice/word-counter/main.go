package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type WordCountResult struct {
	File      string `json:"file"`
	WordCount int    `json:"word_count"`
}

func countWords(filename string) (int, error) {
	content, err := os.ReadFile(filename)
	if err != nil {
		return 0, fmt.Errorf("read %s: %w", filename, err)
	}

	return len(strings.Fields(string(content))), nil
}

func main() {
	count, err := countWords("sample.txt")
	if err != nil {
		fmt.Println("Word count failed:", err)
		return
	}

	result := WordCountResult{
		File:      "sample.txt",
		WordCount: count,
	}

	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		fmt.Println("Could not create JSON:", err)
		return
	}

	fmt.Println(string(output))
}
