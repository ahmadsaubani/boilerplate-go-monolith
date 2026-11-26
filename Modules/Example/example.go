package Example

func (u example) IsExists(yourName string) (res bool) {
	res = yourName != ""
	return
}
