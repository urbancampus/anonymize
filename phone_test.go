package anonymize_test

import (
	"testing"

	"github.com/urbancampus/anonymize"
)

func TestAnonymizePhone(t *testing.T) {
	tests := []struct {
		got      string
		want     string
		anonRune rune
	}{
		{got: "+33 6 12 34 56 78", want: "+** * ** ** ** 78"},
		{got: "+33612345678", want: "+*********78"},
		{got: "06.12.34.56.78", want: "**.**.**.**.78"},
		{got: "(555) 123-4567", want: "(***) ***-**67"},
		{got: "+33 6 12 34 56 78 ext 9", want: "+** * ** ** ** *8 *** 9"},
		{got: "+33 6 12 34 56 78", want: "+•• • •• •• •• 78", anonRune: '•'},
		{got: "123", want: "*23"},
		{got: "12", want: "**"},
		{got: "7", want: "*"},
		{got: "call me", want: "**** **"},
		{got: "   ", want: "   "},
		{got: "", want: ""},
	}

	for _, test := range tests {
		var result string

		if test.anonRune > 0 {
			result = anonymize.PhoneWithCustomRune(test.got, test.anonRune)
		} else {
			result = anonymize.Phone(test.got)
		}

		if test.want != result {
			t.Errorf("Incorrect result for '%v': got '%v', want '%v'", test.got, result, test.want)
		}
	}
}
