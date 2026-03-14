package order

func checkLuhn(orderNumber string) bool {
	if orderNumber == "" {
		return false
	}

	for _, r := range orderNumber {
		if r < '0' || r > '9' {
			return false
		}
	}

	nDigits := len(orderNumber)
	sum := 0

	for i := nDigits - 1; i >= 0; i-- {
		digit := int(orderNumber[i] - '0')

		posFromRight := nDigits - 1 - i
		if posFromRight%2 == 1 {
			digit *= 2
			if digit > 9 {
				digit -= 9
			}
		}
		sum += digit
	}

	return sum%10 == 0
}
