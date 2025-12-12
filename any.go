package student

func Any(f func(string) bool, a []string) bool {
	for i := 0; i < len(a); i++ {
		if f(a[i]) == true {
			return true // Dès qu'on trouve un true, on retourne true
		} else {
			continue // Sinon on continue à chercher
		}
	}
	return false // Aucun élément trouvé = false
}
