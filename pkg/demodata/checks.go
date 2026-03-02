package demodata

var (
	emails   map[string]int = make(map[string]int)
	username map[string]int = make(map[string]int)
	code     map[string]int = make(map[string]int)
)

func check(checkMap map[string]int, v string) bool {
	cnt, ok := checkMap[v]
	cnt++
	checkMap[v] = cnt

	return !ok
}

func Email(email string) bool {
	return check(emails, email)
}

func Username(u string) bool {
	return check(username, u)
}
func Code(u string) bool {
	return check(code, u)
}
