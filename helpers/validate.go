package helpers

import "fmt"

// returns an error naming the first character we can't draw
func ValidateInput(s string) error {
	for _, char := range s {
		if char < 32 || char > 126 {
			//the %q prints a rune in quotes
			return fmt.Errorf("unsupported character %q, only latin letters, digits and symbols are allowed", char)
		}
	}
	return nil
}
