package student

func IsSorted(f func(a, b int) int, a []int) bool {
	if len(a) <= 1 {
		return true
	}

	// Déterminer l'ordre (croissant ou décroissant)
	order := 0
	for i := 0; i < len(a)-1; i++ {
		cmp := f(a[i], a[i+1])
		if cmp != 0 {
			order = cmp
			break
		}
	}

	// Vérifier que tout respecte cet ordre
	for i := 0; i < len(a)-1; i++ {
		cmp := f(a[i], a[i+1])
		if cmp != 0 {
			if order > 0 && cmp < 0 {
				return false
			}
			if order < 0 && cmp > 0 {
				return false
			}
		}
	}

	return true
}
