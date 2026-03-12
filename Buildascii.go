package main

import "strings"

func buildAscii(text string, bannerLines []string) (string, int) {
	if text == "" {
		return "", 200
	}

	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	var result strings.Builder

	for _, line := range lines {

		if line == "" {
			result.WriteString("\n")
			continue
		}

		for i := 1; i <= 8; i++ {

			for _, char := range line {

				if char < 32 || char > 126 {
					return "400 Bad Request: Non-ASCII character", 400
				}

				index := (int(char)-32)*9 + i

				if index >= len(bannerLines) {
					return "500 Internal Server Error", 500
				}

				result.WriteString(bannerLines[index])
			}

			result.WriteString("\n")
		}
	}

	return result.String(), 200
}
