package helpers

// looks for the start of the shape of a character in the banner
func CharStart(c rune) int {
	rowStart := (c-32)*9 + 1
	return int(rowStart)
}

// returns the full art of the input
func RenderWord(word string, banner []string) string {
	var result string
	if len(word) == 0 {
		return result
	}
	for row := range 8 {
		line := ""
		for _, char := range word {
			line = line + banner[CharStart(char)+row]
		}
		result = result + line + "\n"
	}
	return result
}
