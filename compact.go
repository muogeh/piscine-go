package piscine

func Compact(ptr *[]string) int {
	slice := *ptr
	compactIndex := 0

	for i := 0; i < len(slice); i++ {
		if slice[i] != "" {
			slice[compactIndex] = slice[i]
			compactIndex++
		}
	}

	*ptr = slice[:compactIndex]
	return compactIndex
}
