package toml

import "testing"

func TestDecodeBooleans(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{name: "true", src: "flag = true\n", want: `{"flag":{"type":"bool","value":"true"}}`},
		{name: "false", src: "flag = false\n", want: `{"flag":{"type":"bool","value":"false"}}`},
	})
	runRejectCases(t, []rejectCase{
		{name: "capitalized True", src: "a = True\n"},
		{name: "uppercase FALSE", src: "a = FALSE\n"},
		{name: "true with suffix", src: "a = truex\n"},
	})
}

func TestDecodeIntegers(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{name: "decimal", src: "a = 42\n", want: `{"a":{"type":"integer","value":"42"}}`},
		{name: "negative decimal", src: "a = -17\n", want: `{"a":{"type":"integer","value":"-17"}}`},
		{name: "explicit plus", src: "a = +99\n", want: `{"a":{"type":"integer","value":"99"}}`},
		{name: "zero", src: "a = 0\n", want: `{"a":{"type":"integer","value":"0"}}`},
		{name: "underscore grouping", src: "a = 1_000_000\n", want: `{"a":{"type":"integer","value":"1000000"}}`},
		{name: "hexadecimal with underscore", src: "a = 0xdead_beef\n", want: `{"a":{"type":"integer","value":"3735928559"}}`},
		{name: "hexadecimal upper digits", src: "a = 0xFF\n", want: `{"a":{"type":"integer","value":"255"}}`},
		{name: "octal", src: "a = 0o755\n", want: `{"a":{"type":"integer","value":"493"}}`},
		{name: "binary", src: "a = 0b11010110\n", want: `{"a":{"type":"integer","value":"214"}}`},
		{name: "int64 maximum", src: "a = 9223372036854775807\n", want: `{"a":{"type":"integer","value":"9223372036854775807"}}`},
		{name: "int64 minimum", src: "a = -9223372036854775808\n", want: `{"a":{"type":"integer","value":"-9223372036854775808"}}`},
		{name: "hexadecimal int64 maximum", src: "a = 0x7fffffffffffffff\n", want: `{"a":{"type":"integer","value":"9223372036854775807"}}`},
	})
	runRejectCases(t, []rejectCase{
		{name: "leading zero", src: "a = 01\n"},
		{name: "leading zero with sign", src: "a = -01\n"},
		{name: "double underscore", src: "a = 1__0\n"},
		{name: "trailing underscore", src: "a = 1_\n"},
		{name: "underscore after prefix", src: "a = 0x_1\n"},
		{name: "plus on hexadecimal", src: "a = +0xff\n"},
		{name: "uppercase prefix", src: "a = 0XFF\n"},
		{name: "invalid hex digit", src: "a = 0xG\n"},
		{name: "octal digit eight", src: "a = 0o8\n"},
		{name: "binary digit two", src: "a = 0b102\n"},
		{name: "hexadecimal above int64 maximum", src: "a = 0x8000000000000000\n"},
		{name: "decimal above int64 maximum", src: "a = 9223372036854775808\n"},
		{name: "decimal below int64 minimum", src: "a = -9223372036854775809\n"},
		{name: "sign only", src: "a = -\n"},
	})
}

func TestDecodeFloats(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{name: "positive with decimal point", src: "a = +1.0\n", want: `{"a":{"type":"float","value":"1"}}`},
		{name: "negative fraction", src: "a = -0.01\n", want: `{"a":{"type":"float","value":"-0.01"}}`},
		{name: "exponent with plus sign", src: "a = 5e+22\n", want: `{"a":{"type":"float","value":"5e+22"}}`},
		{name: "negative exponent", src: "a = 6.626e-34\n", want: `{"a":{"type":"float","value":"6.626e-34"}}`},
		{name: "underscore grouping in fraction", src: "a = 224_617.445_991_228\n", want: `{"a":{"type":"float","value":"224617.445991228"}}`},
		{name: "exponent without fraction", src: "a = 1e3\n", want: `{"a":{"type":"float","value":"1000"}}`},
		{name: "zero with fraction", src: "a = 0.0\n", want: `{"a":{"type":"float","value":"0"}}`},
		{name: "positive infinity", src: "a = inf\n", want: `{"a":{"type":"float","value":"inf"}}`},
		{name: "explicit positive infinity", src: "a = +inf\n", want: `{"a":{"type":"float","value":"inf"}}`},
		{name: "negative infinity", src: "a = -inf\n", want: `{"a":{"type":"float","value":"-inf"}}`},
		{name: "nan", src: "a = nan\n", want: `{"a":{"type":"float","value":"nan"}}`},
		{name: "signed nan", src: "a = -nan\n", want: `{"a":{"type":"float","value":"nan"}}`},
	})
	runRejectCases(t, []rejectCase{
		{name: "bare leading point", src: "a = .7\n"},
		{name: "trailing point", src: "a = 7.\n"},
		{name: "point then exponent without digits", src: "a = 3.e+20\n"},
		{name: "exponent without digits", src: "a = 1e\n"},
		{name: "double point", src: "a = 1.2.3\n"},
		{name: "fraction underscore at end", src: "a = 1.0_\n"},
		{name: "leading zero in integer part", src: "a = 00.5\n"},
		{name: "uppercase INF", src: "a = INF\n"},
		{name: "mixed case nan", src: "a = NaN\n"},
		{name: "infinity with suffix", src: "a = infx\n"},
	})
}
