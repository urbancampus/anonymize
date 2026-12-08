package anonymize

import "unicode"

// phoneVisibleDigits is the number of last digits that Phone keeps visible.
const phoneVisibleDigits = 2

// Phone anonymizes a phone number. It hides each digit except the last two, and each letter. It keeps the other
// characters, such as '+', spaces, dots, dashes, and parentheses. When the input has two digits or less, it hides
// all of them.
//
// The last two digits are the last two digits of the whole input. When the input has an extension, they include
// the digits of the extension: "+33 6 12 34 56 78 ext 9" gives "+** * ** ** ** *8 *** 9".
func Phone(input string) string {
	return processPhone(input, '*')
}

// PhoneWithCustomRune anonymizes a phone number like Phone. The 'anonRune' parameter is to use your custom rune to hide characters.
func PhoneWithCustomRune(input string, anonRune rune) string {
	return processPhone(input, anonRune)
}

func processPhone(input string, anonRune rune) string {
	runes := []rune(input)

	digitCount := 0
	for _, r := range runes {
		if unicode.IsDigit(r) {
			digitCount++
		}
	}

	visibleDigits := phoneVisibleDigits
	if digitCount <= phoneVisibleDigits {
		visibleDigits = 0
	}

	digitIdx := 0
	for idx, r := range runes {
		switch {
		case unicode.IsDigit(r):
			if digitIdx < digitCount-visibleDigits {
				runes[idx] = anonRune
			}
			digitIdx++
		case unicode.IsLetter(r):
			runes[idx] = anonRune
		}
	}

	return string(runes)
}
