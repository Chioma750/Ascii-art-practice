package main

import "strings"

func TrimArtRows(rows []string) []string {
	result := make([]string, len(rows))

	for key, row := range rows {
		result[key] = strings.TrimRight(row, " ")
	}
	return result
}
