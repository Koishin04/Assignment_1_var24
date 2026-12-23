package isbn

func Clean(s string) string {
	empt := make([]byte, 0, len(s))
	for i := 0; i < len(s); i++ {
		if s[i] != '-' && s[i] != ' ' {
			empt = append(empt, s[i])
		}
	}
	return string(empt)
}

func Valid10(s string) bool {
	s = Clean(s)
	if len(s) != 10 {
		return false
	}

	exp, ok := checkDigit(s[:9])
	if !ok {
		return false
	}

	last := s[9]
	if last == 'x' {
		last = 'X'
	}
	return last == exp
}

func CheckDigit(first9 string) (byte, bool) {
	return checkDigit(Clean(first9))
}

func checkDigit(digits string) (byte, bool) {
	if len(digits) != 9 {
		return 0, false
	}

	sum := 0
	for i := 0; i < len(digits); i++ {
		c := digits[i]
		if c < '0' || c > '9' {
			return 0, false
		}
		sum += (10 - i) * int(c-'0')
	}

	digit := (11 - sum%11) % 11
	if digit == 10 {
		return 'X', true
	}
	return byte('0' + digit), true
}

