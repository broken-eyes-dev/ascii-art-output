package main

import (
	"strings"
	"fmt"
	"os"
)
func main () {
	bannerName := "thinkertoy.txt"

	if len(os.Args) == 3 {
		bannerName = os.Args[2]
	}
	
	content, err := os.ReadFile(bannerName + ".txt")
	if err != nil { 
		fmt.Println(err)
		return
	}
	if len(os.Args) < 2 {
		fmt.Println("missing argument")
		return
	}
	banner := strings.ReplaceAll(string(content), "\r\n", "\n")
	banner = strings.ReplaceAll(banner, "\r", "")
	lines := strings.Split(banner, "\n")

	text := os.Args[1]
	textLines := splitInput(text)

	result := ""

	for _, line := range textLines {
		result += renderLine(line, lines)
	}
	fmt.Print(result)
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
