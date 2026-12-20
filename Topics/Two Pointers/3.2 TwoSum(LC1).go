
func twoSum(numbers []int, target int) []int {
	myMap := make(map[int]int)

	for index, currentNumber := range numbers {
		targetNumber := target - currentNumber
		targetIndex, exists := myMap[targetNumber]
		if exists {
			return []int{index, targetIndex}
		}
		myMap[currentNumber] = index
	}

	return nil

}
