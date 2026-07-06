package users

import (
	"slices"
	"strings"
)

func SearchPerson(data []string, keyword string) []string {
	return slices.DeleteFunc(data, func(user string) bool {
		return !strings.Contains(
			strings.ToLower(user),
			strings.ToLower(keyword),
		)
	})
}
