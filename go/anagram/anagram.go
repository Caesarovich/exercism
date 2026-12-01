package anagram


import (
	"strings" 
	"sort"
)


func sortChars(s string) string {
	runes := []rune(s)
	sort.Slice(runes, func(i, j int) bool {
		return runes[i] < runes[j]
	})
	return string(runes)
}

func Detect(subject string, candidates []string) []string {
	clean_subject := strings.ToLower(subject)
	sorted_subject := sortChars(clean_subject)
	matches := []string{}
	
	for i, candidate := range candidates {
		clean_candidate := strings.ToLower(candidate)
		
		if clean_candidate == clean_subject {
			continue
		}
		
		sorted_candidate := sortChars(clean_candidate)
		
		if sorted_candidate == sorted_subject {
			matches = append(matches, candidates[i])
		}
	}
	
	return matches
}
