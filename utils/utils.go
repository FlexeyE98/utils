package utils

func Contains(str string, arr []string) bool {

	for _, v := range arr {
		if str == v {
			return true
		}
	}
	return false

}
