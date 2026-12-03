package toml

import "testing"

func TestDecodeDatetimes(t *testing.T) {
	runDecodeCases(t, []decodeCase{
		{
			name: "offset date-time with Z",
			src:  "d = 1979-05-27T07:32:00Z\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T07:32:00Z"}}`,
		},
		{
			name: "offset date-time with negative offset",
			src:  "d = 1979-05-27T00:32:00-07:00\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T00:32:00-07:00"}}`,
		},
		{
			name: "offset date-time with positive offset",
			src:  "d = 1979-05-27T07:32:00+05:30\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T07:32:00+05:30"}}`,
		},
		{
			name: "space replaces T delimiter and is encoded with T",
			src:  "d = 1979-05-27 07:32:00Z\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T07:32:00Z"}}`,
		},
		{
			name: "local date-time",
			src:  "d = 1979-05-27T07:32:00\n",
			want: `{"d":{"type":"datetime-local","value":"1979-05-27T07:32:00"}}`,
		},
		{
			name: "local date-time with space delimiter",
			src:  "d = 1979-05-27 07:32:00\n",
			want: `{"d":{"type":"datetime-local","value":"1979-05-27T07:32:00"}}`,
		},
		{
			name: "local date",
			src:  "d = 1979-05-27\n",
			want: `{"d":{"type":"date-local","value":"1979-05-27"}}`,
		},
		{
			name: "local time",
			src:  "d = 07:32:00\n",
			want: `{"d":{"type":"time-local","value":"07:32:00"}}`,
		},
		{
			name: "fractional seconds keep three digits",
			src:  "d = 00:32:00.999999\n",
			want: `{"d":{"type":"time-local","value":"00:32:00.999"}}`,
		},
		{
			name: "fraction truncated not rounded in offset date-time",
			src:  "d = 1979-05-27T07:32:00.123456789Z\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T07:32:00.123Z"}}`,
		},
		{
			name: "short fraction is kept as written",
			src:  "d = 1979-05-27T07:32:00.5Z\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T07:32:00.5Z"}}`,
		},
		{
			name: "leap day in leap year",
			src:  "d = 2024-02-29\n",
			want: `{"d":{"type":"date-local","value":"2024-02-29"}}`,
		},
		{
			name: "end-of-day boundary values",
			src:  "d = 1979-12-31T23:59:59Z\n",
			want: `{"d":{"type":"datetime","value":"1979-12-31T23:59:59Z"}}`,
		},
		{
			name: "datetime followed by comment",
			src:  "d = 1979-05-27T07:32:00Z # note\n",
			want: `{"d":{"type":"datetime","value":"1979-05-27T07:32:00Z"}}`,
		},
	})

	runRejectCases(t, []rejectCase{
		{name: "February 30", src: "d = 1979-02-30\n"},
		{name: "February 29 in common year", src: "d = 1900-02-29\n"},
		{name: "month 13", src: "d = 1979-13-01\n"},
		{name: "month 00", src: "d = 1979-00-01\n"},
		{name: "day 00", src: "d = 1979-05-00\n"},
		{name: "day 32", src: "d = 1979-05-32\n"},
		{name: "hour 24", src: "d = 24:00:00\n"},
		{name: "minute 60", src: "d = 07:60:00\n"},
		{name: "offset hour 24", src: "d = 1979-05-27T07:32:00+24:00\n"},
		{name: "offset minute 60", src: "d = 1979-05-27T07:32:00+01:60\n"},
		{name: "time without seconds", src: "d = 07:32\n"},
		{name: "date-time without seconds", src: "d = 1979-05-27T07:32Z\n"},
		{name: "offset without colon", src: "d = 1979-05-27T07:32:00+0700\n"},
		{name: "offset without sign", src: "d = 1979-05-27T07:32:0007:00\n"},
		{name: "trailing decimal point", src: "d = 07:32:00.\n"},
		{name: "separator without time", src: "d = 1979-05-27T\n"},
		{name: "date with slashes", src: "d = 1979/05/27\n"},
		{name: "space-separated offset", src: "d = 1979-05-27T07:32:00 Z\n"},
	})
}
