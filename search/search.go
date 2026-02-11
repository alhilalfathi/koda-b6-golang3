package search

import "strings"

func SearchName(users []string, name string) []string {
	var result []string
	for _, v := range users {
		if strings.Contains(strings.ToLower(v), strings.ToLower(name)) {
			result = append(result, v)
		}
	}
	return result
}
