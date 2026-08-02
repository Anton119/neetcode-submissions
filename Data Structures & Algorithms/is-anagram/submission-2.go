func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}

	Smap := make(map[rune]int)
	Tmap := make(map[rune]int)

	for i, ch := range s {
		Smap[ch]++
		Tmap[rune(t[i])]++
	}

	fmt.Println(Smap)
	fmt.Println(Tmap)

	for key, _ := range Smap {
		if Smap[key] != Tmap[key] {
			return false
		}
	}
	return true
}