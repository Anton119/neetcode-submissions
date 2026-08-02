func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	sLower := strings.ToLower(s)
	tLower := strings.ToLower(t)

	mapS := make(map[rune]int)
	mapT := make(map[rune]int)

	for i, v := range sLower {
		mapS[v]++
		mapT[rune(tLower[i])]++
	}

	for k, v := range mapS {
		if v != mapT[k] {
			return false
		} 
	}

	return true
}