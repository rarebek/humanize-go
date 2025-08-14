package languages

import (
	"testing"
)

func Test(t *testing.T) {
	tests := []struct {
		n    int
		want string
	}{
		{0, "nol"},
		{1, "bir"},
		{2, "ikki"},
		{10, "o‘n"},
		{11, "o‘n bir"},
		{19, "o‘n to‘qqiz"},
		{42, "qirq ikki"},
		{100, "yuz"},
		{101, "bir yuz bir"},
		{111, "bir yuz o‘n bir"},
		{1000, "bir ming"},
		{1001, "bir ming bir"},
		{1010, "bir ming o‘n"},
		{1100, "bir ming bir yuz"},
		{1000000, "bir million"},
		{1000001, "bir million bir"},
		{1000010, "bir million o‘n"},
		{1000011, "bir million o‘n bir"},
		{1111111, "bir million bir yuz o‘n bir ming bir yuz o‘n bir"},

		// https://github.com/Humanizr/Humanizer/blob/main/src/Humanizer.Tests/Localisation/uz-Latn-UZ/NumberToWordsTests.cs
		{0, "nol"},
		{1, "bir"},
		{10, "o‘n"},
		{11, "o‘n bir"},
		{12, "o‘n ikki"},
		{13, "o‘n uch"},
		{14, "o‘n to‘rt"},
		{15, "o‘n besh"},
		{16, "o‘n olti"},
		{17, "o‘n yetti"},
		{18, "o‘n sakkiz"},
		{19, "o‘n to‘qqiz"},
		{20, "yigirma"},
		{30, "o‘ttiz"},
		{40, "qirq"},
		{50, "ellik"},
		{60, "oltmish"},
		{70, "yetmish"},
		{80, "sakson"},
		{90, "to‘qson"},
		{100, "yuz"},
		{200, "ikki yuz"},
		{300, "uch yuz"},
		{400, "to‘rt yuz"},
		{500, "besh yuz"},
		{600, "olti yuz"},
		{700, "yetti yuz"},
		{800, "sakkiz yuz"},
		{900, "to‘qqiz yuz"},
		{1000, "bir ming"},
		{2000, "ikki ming"},
		{3000, "uch ming"},
		{10000, "o‘n ming"},
		{100000, "yuz ming"},
		{100100, "yuz ming bir yuz"},
		{200100, "ikki yuz ming bir yuz"},
		{1000000, "bir million"},
		{1001000, "bir million bir ming"},
		{1000100, "bir million bir yuz"},
		{2000000, "ikki million"},
		{10000000, "o‘n million"},
		{100000000, "yuz million"},
		{100001000, "yuz million bir ming"},
		{1000000000, "bir milliard"},
		{2000000000, "ikki milliard"},
		{122, "bir yuz yigirma ikki"},
		{3501, "uch ming besh yuz bir"},
		{111, "bir yuz o‘n bir"},
		{1112, "bir ming bir yuz o‘n ikki"},
		{11213, "o‘n bir ming ikki yuz o‘n uch"},
		{121314, "bir yuz yigirma bir ming uch yuz o‘n to‘rt"},
		{2132415, "ikki million bir yuz o‘ttiz ikki ming to‘rt yuz o‘n besh"},
		{12345516, "o‘n ikki million uch yuz qirq besh ming besh yuz o‘n olti"},
		{751633617, "yetti yuz ellik bir million olti yuz o‘ttiz uch ming olti yuz o‘n yetti"},
		{1111111118, "bir milliard bir yuz o‘n bir million bir yuz o‘n bir ming bir yuz o‘n sakkiz"},
		{-751633617, "minus yetti yuz ellik bir million olti yuz o‘ttiz uch ming olti yuz o‘n yetti"},
	}

	for _, tt := range tests {
		value := Uz.IntToWords(tt.n)
		if value != tt.want {
			t.Errorf("IntToWords. for number %v expected %s, got %s", tt.n, tt.want, value)
		}
	}
}
