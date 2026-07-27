func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	Smap := make(map[string]int)
	Tmap := make(map[string]int)

	for i := 0; i < len(s); i++ {
		Smap[string(rune(s[i]))]++
		Tmap[string(rune(t[i]))]++
	}

	for key, val := range Smap {
		if val != Tmap[key] {
			return false
		}
	}

	return true
}