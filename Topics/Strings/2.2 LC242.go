
func isAnagram(s string, t string) bool {
	myMap := make(map[rune]int)

	if len(s) != len(t) {
		return false
	}

	for _, char := range s {
		value, exists := myMap[char]
		if exists {
			myMap[char] = value + 1
		} else {
			myMap[char] = 1
		}
	}

	for _, char := range t {
		value, exists := myMap[char]
		if !exists {
			return false
		} else {
			myMap[char] = value - 1
			if myMap[char] == 0 {
				delete(myMap, char)
			}
		}
	}

	return len(myMap) == 0
}
