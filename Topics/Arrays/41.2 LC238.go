func productExceptSelf(arr []int) []int {
	result := make([]int, len(arr))
	prefix := 1

	for i, value := range arr {
		result[i] = prefix
		prefix *= value
	}

	suffix := 1

	for i := len(arr) - 1; i >= 0; i-- {
		result[i] *= suffix
		suffix *= arr[i]
	}

	return result
}
