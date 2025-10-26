package piscine

func StringToIntSlice(str string) []int {
	var result []int
	for i := 0; i < len(str); i++ {
		result = append(result, int(str[i]))
	}
	return result
}
