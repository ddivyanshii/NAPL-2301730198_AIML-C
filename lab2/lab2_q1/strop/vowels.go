package strop

import "unicode"

func CountVowels(s string) int {
	total := 0
	for _, ch := range s {
		switch unicode.ToLower(ch) {
		case 'a', 'e', 'i', 'o', 'u':
			total++
		}
	}
	return total
}
