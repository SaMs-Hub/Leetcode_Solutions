func merge(arr [][]int) [][]int {
	result := [][]int{}
	sort.Slice(arr, func(i int, j int) bool {
		return arr[i][0] < arr[j][0]
	})

	for _, value := range arr {
		start := value[0]
		end := value[1]

		if len(result) == 0 || start > result[len(result)-1][1] {
			result = append(result, value)
		} else {
			last := result[len(result)-1]
			last[1] = max(last[1], end)
		}
	}

	return result

}
