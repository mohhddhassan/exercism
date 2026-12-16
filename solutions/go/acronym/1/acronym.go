// This is a "stub" file.  It's a little start on your solution.
// It's not a complete solution though; you have to write some code.

// Package acronym should have a package comment that summarizes what it's about.
// https://golang.org/doc/effective_go.html#commentary
package acronym
import (
	"strings"
	"unicode"
)
// Abbreviate should have a comment documenting it.
func Abbreviate(s string) string {
	r := strings.NewReplacer("'", "", "’", "")
	cleaned := r.Replace(s)
   words := strings.FieldsFunc(cleaned, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	})
    var result []string

    for _, word := range words {
        result = append(result, string([]rune(word)[0]))	
    }
    return strings.ToUpper(strings.Join(result, ""))
}
