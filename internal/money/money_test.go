package money

import (
	"math"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		name string
		in   Milli
		want string
	}{
		{"zero", 0, "0.00"},
		{"one cent", 10, "0.01"},
		{"whole", 12000, "12.00"},
		{"cents", 12340, "12.34"},
		{"thousands", 1234500, "1,234.50"},
		{"negative thousands", -1234500, "-1,234.50"},
		{"exact thousand", 1000000, "1,000.00"},
		{"below thousand", 999990, "999.99"},
		{"millions", 1234567890, "1,234,567.89"},
		{"round half up", 1005, "1.01"},
		{"round half away from zero negative", -1005, "-1.01"},
		{"round down", 1004, "1.00"},
		{"round down negative", -1004, "-1.00"},
		{"round up", 1006, "1.01"},
		{"round carries into whole", 999995, "1,000.00"},
		{"tiny negative rounds to zero", -4, "0.00"},
		{"tiny negative rounds away", -5, "-0.01"},
		{"max", math.MaxInt64, "9,223,372,036,854,775.81"},
		{"min", math.MinInt64, "-9,223,372,036,854,775.81"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Format(tt.in))
		})
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want Milli
	}{
		{"integer", "12", 12000},
		{"one decimal", "12.3", 12300},
		{"two decimals", "12.34", 12340},
		{"three decimals", "12.345", 12345},
		{"thousands separator", "1,234.56", 1234560},
		{"two separators", "1,234,567", 1234567000},
		{"negative", "-5", -5000},
		{"leading plus", "+5", 5000},
		{"negative with separator", "-1,234.50", -1234500},
		{"zero", "0", 0},
		{"negative zero", "-0", 0},
		{"zero decimals", "0.00", 0},
		{"no integer part", ".5", 500},
		{"negative no integer part", "-.25", -250},
		{"surrounding spaces", "  7.5 ", 7500},
		{"leading zeros", "007", 7000},
		{"max", "9223372036854775.807", math.MaxInt64},
		{"min", "-9223372036854775.808", math.MinInt64},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.in)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseErrors(t *testing.T) {
	tests := []struct {
		name string
		in   string
	}{
		{"empty", ""},
		{"spaces only", "   "},
		{"sign only", "-"},
		{"dot only", "."},
		{"letters", "abc"},
		{"letters after digits", "12a"},
		{"letters in decimals", "1.2a"},
		{"four decimals", "1.2345"},
		{"multiple dots", "1.2.3"},
		{"trailing dot", "5."},
		{"double sign", "--5"},
		{"sign after digits", "5-"},
		{"inner space", "1 000"},
		{"short group", "1,23"},
		{"long group", "1,2345"},
		{"long first group", "1234,567"},
		{"leading comma", ",123"},
		{"trailing comma", "123,"},
		{"double comma", "1,,234"},
		{"comma in decimals", "1.2,3"},
		{"overflow", "9223372036854776"},
		{"underflow", "-9223372036854775.809"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.in)
			assert.Error(t, err)
		})
	}
}

func TestParseFormatRoundTrip(t *testing.T) {
	for _, s := range []string{"0.00", "0.01", "-0.01", "12.34", "-1,234.50", "1,234,567.89"} {
		got, err := Parse(s)
		require.NoError(t, err)
		assert.Equal(t, s, Format(got))
	}
}

func TestSplitFlow(t *testing.T) {
	tests := []struct {
		name            string
		in              Milli
		outflow, inflow Milli
	}{
		{"zero", 0, 0, 0},
		{"outflow", -54200, 54200, 0},
		{"inflow", 2500000, 0, 2500000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, in := SplitFlow(tt.in)
			assert.Equal(t, tt.outflow, out)
			assert.Equal(t, tt.inflow, in)
			assert.Equal(t, tt.in, FromFlow(out, in))
		})
	}
}

func TestFromFlow(t *testing.T) {
	tests := []struct {
		name            string
		outflow, inflow Milli
		want            Milli
	}{
		{"zero", 0, 0, 0},
		{"outflow stored negative", 54200, 0, -54200},
		{"inflow", 0, 2500000, 2500000},
		{"both net", 1000, 3000, 2000},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, FromFlow(tt.outflow, tt.inflow))
		})
	}
}
