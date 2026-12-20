package helpers

import (
	"errors"
	"fmt"
	"strings"
)

var ErrBadInput = errors.New("Bad Input")

// GenerateArt returns the ASCII art of text using the chosen banner.
func GenerateArt(text, bannerName string) (string, error) {
	// only these 3 names are allowed
	// %w wraps ErrBadInput, so errors.Is still sees it, and adds our message
	if bannerName != "standard" && bannerName != "shadow" && bannerName != "thinkertoy" {
		return "", fmt.Errorf("%w: banner must be standard, shadow or thinkertoy", ErrBadInput)
	}
	if text == "" {
		return "", fmt.Errorf("%w: please type some text", ErrBadInput)
	}

	// browsers send \r\n for a line break
	text = strings.ReplaceAll(text, "\r\n", "\n")
	lines := strings.Split(text, "\n")

	for _, line := range lines {
		// keep ValidateInput's message (it names the character) after our wrapper
		if err := ValidateInput(line); err != nil {
			return "", fmt.Errorf("%w: %v", ErrBadInput, err)
		}
	}

	banner, err := LoadBanner("banner/" + bannerName + ".txt")
	if err != nil {
		return "", err
	}

	// only line breaks: one blank line per break
	// forms always send line breaks as \r\n, on any OS
	if strings.Trim(text, "\n") == "" {
		return strings.Repeat("\n", len(lines)-1), nil
	}

	result := ""
	for _, line := range lines {
		if line == "" {
			result += "\n"
		} else {
			result += RenderWord(line, banner)
		}
	}
	return result, nil
}
