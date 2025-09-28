package phase1

func WordFrequencyCounter (words[] string) map[string]int {
	var counter map[string]int = make(map[string]int)

	for i := range words {
		var count, ok = counter[words[i]]
		if ok {
			counter[words[i]] = count + 1
		} else {
			counter[words[i]] = 1
		}
	}

	return counter
}