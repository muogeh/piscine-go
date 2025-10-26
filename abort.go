package piscine

func Abort(a, b, c, d, e int) int {
	arr := []int{a, b, c, d, e}

	// Simple bubble sort for 5 elements
	for i := 0; i < len(arr); i++ {
		for j := 0; j < len(arr)-1-i; j++ {
			if arr[j] > arr[j+1] {
				arr[j], arr[j+1] = arr[j+1], arr[j]
			}
		}
	}

	// Return the middle element (index 2)
	return arr[2]
}
