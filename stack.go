package main

func StackTwo(top []string, bottom []string) []string {
	new := len(top) + len(bottom)

	result := make([]string, new)

	copy(result[:len(top)], top)

	copy(result[:len(bottom)], bottom)

	return result
}

func StackAll(blocks [][]string) []string {
	result := []string{}

	for _, block := range blocks {
		StackTwo(result, block)
	}

	return result
}
