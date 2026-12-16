package pangram
import "strings"
func IsPangram(input string) bool {
	inputa := strings.ToLower(input)
	caserr := make(map[rune]bool)
	for _,char := range inputa {
		if char >= 'a' && char <= 'z'{
			caserr[char] = true 
		}
	}
	return len(caserr) == 26 
}
