package student

func ConvertBase(nbr, baseFrom, baseTo string) string {
	value := 0
	for _, digit := range nbr {
		index := 0
		for i, v := range baseFrom {
			if v == digit {
				index = i
				break
			}
		}
		value = value*len(baseFrom) + index
	}
	if value == 0 {
		return string(baseTo[0])
	}
	result := ""
	for value > 0 {
		remainder := value % len(baseTo)
		result = string(baseTo[remainder]) + result
		value /= len(baseTo)
	}
	return result
}
