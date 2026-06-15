package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

const charHeight = 8

func GetBanner(name string) ([]string, error) {
	validBanners := map[string]bool{
		"standard":   true,
		"shadow":     true,
		"thinkertoy": true,
	}

	if !validBanners[name] {
		return nil, fmt.Errorf("invalid banner style: %s", name)
	}

	url := "https://acad.learn2earn.ng/api/content/root/01-edu_module/content/ascii-art/" + name + ".txt"

	resp, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("network error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch banner, status code: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %v", err)
	}

	rawText := strings.ReplaceAll(string(data), "\r\n", "\n")

	return strings.Split(rawText, "\n"), nil
}

func buildBanner(input string, banner []string) string {
	var result strings.Builder

	input = strings.ReplaceAll(input, "\\n", "\n")

	input = strings.ReplaceAll(input, "\r\n", "\n")

	lines := strings.Split(input, "\n")

	for li, text := range lines {

		if text == "" {
			if li < len(lines)-1 {
				result.WriteString("\n")
			}
			continue
		}

		for row := 0; row < charHeight; row++ {
			for _, r := range text {
				if r < 32 || r > 126 {
					continue
				}

				index := (int(r)-32)*9 + 1 + row

				if index < len(banner) {
					result.WriteString(banner[index])
				}
			}
			result.WriteString("\n")
		}
	}

	return result.String()
}

func processor(input, style string) string {
	banner, err := GetBanner(style)
	if err != nil {
		fmt.Println("Error:", err)
		return ""
	}

	// Build ASCII art
	return buildBanner(input, banner)
}
