package student

func Join(strs []string, sep string) string {
	if len(strs) == 0 {
		return ""
	}
	if len(strs) == 1 {
		return strs[0]
	}
	totalLen := 0
	for _, str := range strs {
		totalLen += len(str)
	}
	totalLen += len(sep) * (len(strs) - 1)
	result := make([]byte, 0, totalLen)
	result = append(result, strs[0]...)
	for i := 1; i < len(strs); i++ {
		result = append(result, sep...)
		result = append(result, strs[i]...)
	}
	return string(result)
}
