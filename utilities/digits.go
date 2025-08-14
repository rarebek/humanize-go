package utilities

func IntToDigits(n int) int {
	if n == 0 {
		return 0
	}

	if n < 10 {
		return 1
	}

	if n < 0 {
		n *= -1
	}

	result := 1

	for {
		r := n % 10
		n = (n - r) / 10
		if n > 0 {
			result += 1
		} else {
			break
		}
	}

	return result
}

func DigitsToDivider(n int) int {
	if n == 0 {
		return 1
	}

	result := 1

	for range n - 1 {
		result *= 10
	}

	return result
}

func IntTo3Chunks(n int) []int {
	if n < 0 {
		n *= -1
	}
	result := []int{}
	remainder := 0

	if n == 0 {
		return []int{0}
	}

	for n > 0 {
		remainder = n % 1000
		result = append(result, remainder)
		n = (n - remainder) / 1000
	}

	head, tail, temp := 0, len(result)-1, 0

	for head < tail {
		temp = result[head]
		result[head] = result[tail]
		result[tail] = temp
		head += 1
		tail -= 1
	}

	return result
}
