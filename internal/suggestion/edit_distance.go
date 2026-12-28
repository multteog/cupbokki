// Package suggestion measures how far a mistyped word is from the names it may have meant.
package suggestion

// EditDistance returns the smallest number of bytes that must be inserted, removed or replaced
// to turn first into second.
func EditDistance(first string, second string) int {
	previous := make([]int, len(second)+1)
	current := make([]int, len(second)+1)
	for column := range previous {
		previous[column] = column
	}
	for row := 1; row <= len(first); row++ {
		current[0] = row
		for column := 1; column <= len(second); column++ {
			replacement := previous[column-1]
			if first[row-1] != second[column-1] {
				replacement++
			}
			current[column] = min(previous[column]+1, current[column-1]+1, replacement)
		}
		previous, current = current, previous
	}
	return previous[len(second)]
}
