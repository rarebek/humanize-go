package languages

import (
	"fmt"

	"github.com/uzinfocom-org/humanize-go/utilities"
)

type UzDef struct {
	Ones    []string
	Tens    []string
	Hundred string
	Ns      []string
}

func (l *UzDef) IntToWords(n int) string {
	if l == nil || len(l.Ones) != 10 || len(l.Tens) != 9 {
		return ""
	}

	if n == 0 {
		return l.Ones[0]
	}
	result := ""

	if n < 0 {
		n *= -1
		result = "minus"
	}

	var hundreds, tens, ones, onesAndTens, ns int
	var word string

	chunks := utilities.IntTo3Chunks(n)

	for i, n := range chunks {
		if n == 0 {
			continue
		}

		ns = len(chunks) - i - 2
		onesAndTens = n % 100
		hundreds = (n - onesAndTens) / 100
		ones = onesAndTens % 10
		tens = (onesAndTens - ones) / 10
		word = ""

		if n == 100 && i == 0 {
			word = fmt.Sprintf("%s %s", word, l.Hundred)
		} else if hundreds != 0 {
			word = fmt.Sprintf("%s %s %s", word, l.Ones[hundreds], l.Hundred)
		}

		if tens != 0 {
			word = fmt.Sprintf("%s %s", word, l.Tens[tens-1])
		}

		if ones != 0 {
			word = fmt.Sprintf("%s %s", word, l.Ones[ones])
		}

		if ns >= 0 && len(l.Ns) > ns {
			word = fmt.Sprintf("%s %s", word, l.Ns[ns])
		}

		if result == "" {
			result = word[1:]
		} else {
			result = fmt.Sprintf("%s %s", result, word[1:])
		}
	}

	return result
}

var Uz = UzDef{
	Ones: []string{
		"nol",
		"bir",
		"ikki",
		"uch",
		"to‘rt",
		"besh",
		"olti",
		"yetti",
		"sakkiz",
		"to‘qqiz",
	},
	Tens: []string{
		"o‘n",
		"yigirma",
		"o‘ttiz",
		"qirq",
		"ellik",
		"oltmish",
		"yetmish",
		"sakson",
		"to‘qson",
	},
	Hundred: "yuz",
	Ns: []string{
		"ming",
		"million",
		"milliard",
	},
}
