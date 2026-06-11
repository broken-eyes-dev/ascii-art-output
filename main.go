package main

import (
	"strings"
	"fmt"
	"os"
)
func main () {
	if len(os.Args) < 2 {
		fmt.Println("missing argument")
		return
	}

	outputFile := ""
	text := ""
	bannerName := "thinkertoy"

	if strings.HasPrefix(os.Args[1], "--output=") {
		outputFile = strings.TrimPrefix(os.Args[1], "--output=")

		if outputFile == "" || len(os.Args) != 4 {
			printUsage()
			return
		}

		text = os.Args[2]
		bannerName = os.Args[3]
	} else {
		if len(os.Args) > 3 {
			printUsage()
			return
		}
		
		text = os.Args[1]

		if len(os.Args) == 3 {
			bannerName = os.Args[2]
		}
	}

	content, err := os.ReadFile(bannerName + ".txt")
	if err != nil { 
		fmt.Println(err)
		return
	}

	banner := strings.ReplaceAll(string(content), "\r\n", "\n")
	banner = strings.ReplaceAll(banner, "\r", "")
	lines := strings.Split(banner, "\n")

	textLines := splitInput(text)

	result := ""

	for _, line := range textLines {
		result += renderLine(line, lines)
	}

	if outputFile != "" {
		err = os.WriteFile(outputFile, []byte(result), 0644)
		if err != nil {
			fmt.Println(err)
			return
		}
	} else {
		fmt.Print(result)
	}
}

func renderLine(text string, lines []string) string {
	allLetters := [][]string{}

	for _, letter := range text {
		letterLines := getCharacter(letter, lines)
		allLetters = append(allLetters, letterLines)
	}
	
	result :=""
	// Print row by row so characters appear side by side
	for row := 0; row < 8; row++ {
		for _, currentLetter := range allLetters {
			result += currentLetter[row]
		}
		result += "\n"
	}
	return result
}

func getCharacter(char rune, lines []string) []string {
	// Each ASCII character occupies 9 lines (8 for drawing + 1 empty separator line)
	index := int(char) - 32
	start := index*9 + 1
	return lines[start : start+8]
}

func splitInput(text string) []string {
	return strings.Split(text, "\\n")
}

func printUsage() {
	fmt.Println("Usage: go run . [OPTION] [STRING] [BANNER]")
	fmt.Println()
	fmt.Println("EX: go run . --output=<fileName.txt> something standard")
}