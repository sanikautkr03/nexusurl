package base62

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"

func Encode(value int64) string {
	if value == 0 {
		return string(alphabet[0])
	}

	encoded := ""
	for value > 0 {
		remainder := value % 62
		encoded = string(alphabet[remainder]) + encoded
		value /= 62
	}
	return encoded
}

func Decode(encoded string) int64 {
	var value int64
	for _, r := range encoded {
		value = value*62 + int64(indexOf(r))
	}
	return value
}

func indexOf(r rune) int {
	for i, c := range alphabet {
		if c == r {
			return i
		}
	}
	return 0
}
