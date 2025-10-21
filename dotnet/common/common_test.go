package common

import (
	"bytes"
	"testing"
)

// TestEncode7BitInt tests the 7-bit integer encoding function
func TestEncode7BitInt(t *testing.T) {
	testCases := []struct {
		name     string
		input    int64
		expected []byte
	}{
		{
			name:     "Zero",
			input:    0,
			expected: []byte{0x00},
		},
		{
			name:     "Small number (127)",
			input:    127,
			expected: []byte{0x7F},
		},
		{
			name:     "128 requires 2 bytes",
			input:    128,
			expected: []byte{0x80, 0x01},
		},
		{
			name:     "Large number",
			input:    16384,
			expected: []byte{0x80, 0x80, 0x01},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result := Encode7BitInt(tc.input)
			if !bytes.Equal(result, tc.expected) {
				t.Errorf("Encode7BitInt(%d) = %v, want %v", tc.input, result, tc.expected)
			}
		})
	}
}

// TestWrite7BitInt tests writing 7-bit integers to a buffer
func TestWrite7BitInt(t *testing.T) {
	testCases := []struct {
		name     string
		input    int64
		expected []byte
	}{
		{
			name:     "Zero",
			input:    0,
			expected: []byte{0x00},
		},
		{
			name:     "127",
			input:    127,
			expected: []byte{0x7F},
		},
		{
			name:     "128",
			input:    128,
			expected: []byte{0x80, 0x01},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			Write7BitInt(&buf, tc.input)
			if !bytes.Equal(buf.Bytes(), tc.expected) {
				t.Errorf("Write7BitInt(%d) wrote %v, want %v", tc.input, buf.Bytes(), tc.expected)
			}
		})
	}
}

// TestWriteLengthPrefixedString tests writing length-prefixed strings
func TestWriteLengthPrefixedString(t *testing.T) {
	testCases := []struct {
		name  string
		input string
	}{
		{
			name:  "Empty string",
			input: "",
		},
		{
			name:  "Short string",
			input: "test",
		},
		{
			name:  "String with special characters",
			input: "Hello, 世界!",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			WriteLengthPrefixedString(&buf, tc.input)
			// Verify that something was written
			if buf.Len() == 0 && len(tc.input) > 0 {
				t.Errorf("WriteLengthPrefixedString() wrote nothing for non-empty input")
			}
		})
	}
}

// TestWriteByte tests writing a single byte
func TestWriteByte(t *testing.T) {
	var buf bytes.Buffer
	testByte := byte(0x42)

	WriteByte(&buf, testByte)

	if buf.Bytes()[0] != testByte {
		t.Errorf("WriteByte() wrote %x, want %x", buf.Bytes()[0], testByte)
	}
}

// TestWriteInt32 tests writing a 32-bit integer
func TestWriteInt32(t *testing.T) {
	testCases := []struct {
		name     string
		input    int32
		expected []byte
	}{
		{
			name:     "Zero",
			input:    0,
			expected: []byte{0x00, 0x00, 0x00, 0x00},
		},
		{
			name:     "One",
			input:    1,
			expected: []byte{0x01, 0x00, 0x00, 0x00},
		},
		{
			name:     "Negative one",
			input:    -1,
			expected: []byte{0xFF, 0xFF, 0xFF, 0xFF},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			WriteInt32(&buf, tc.input)
			if !bytes.Equal(buf.Bytes(), tc.expected) {
				t.Errorf("WriteInt32(%d) wrote %v, want %v", tc.input, buf.Bytes(), tc.expected)
			}
		})
	}
}

// TestWriteBoolean tests writing boolean values
func TestWriteBoolean(t *testing.T) {
	testCases := []struct {
		name     string
		input    bool
		expected byte
	}{
		{
			name:     "True",
			input:    true,
			expected: 0x01,
		},
		{
			name:     "False",
			input:    false,
			expected: 0x00,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			WriteBoolean(&buf, tc.input)
			if buf.Bytes()[0] != tc.expected {
				t.Errorf("WriteBoolean(%v) wrote %x, want %x", tc.input, buf.Bytes()[0], tc.expected)
			}
		})
	}
}
