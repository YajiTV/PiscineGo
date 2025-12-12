package student

func MakeRange(min, max int) []int {
	if min >= max {
		return nil
	}
	taille := max - min
	result := make([]int, taille)
	for i := 0; i < taille; i++ {
		result[i] = min + i
	}
	return result
}
