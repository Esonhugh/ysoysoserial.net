package formatters

import (
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
	"testing"
)

// TestBinaryFormatter tests the BinaryFormatter
func TestBinaryFormatter(t *testing.T) {
	// Create a test stream
	chain := &gadgetchains.TextFormattingRunProperties{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Fatalf("Failed to generate test stream: %v", err)
	}

	formatter := &BinaryFormatter{}
	result, err := formatter.Generate(stream)
	if err != nil {
		t.Errorf("BinaryFormatter.Generate() error = %v", err)
	}
	if len(result) == 0 {
		t.Errorf("BinaryFormatter.Generate() returned empty result")
	}
	// Should end with newline
	if result[len(result)-1] != '\n' {
		t.Errorf("BinaryFormatter output should end with newline")
	}
}

// TestLosFormatter tests the LosFormatter
func TestLosFormatter(t *testing.T) {
	// Create a test stream
	chain := &gadgetchains.TextFormattingRunProperties{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Fatalf("Failed to generate test stream: %v", err)
	}

	formatter := &LosFormatter{}
	result, err := formatter.Generate(stream)
	if err != nil {
		t.Errorf("LosFormatter.Generate() error = %v", err)
	}
	if len(result) == 0 {
		t.Errorf("LosFormatter.Generate() returned empty result")
	}
	// Should start with magic bytes
	if result[0] != 0xff || result[1] != 1 || result[2] != TOKEN_BINARY_SERIALIZED {
		t.Errorf("LosFormatter output should start with correct magic bytes")
	}
}

// TestSoapFormatter tests the SoapFormatter
func TestSoapFormatter(t *testing.T) {
	// Create a test stream
	chain := &gadgetchains.TextFormattingRunProperties{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Fatalf("Failed to generate test stream: %v", err)
	}

	formatter := &SoapFormatter{}
	result, err := formatter.Generate(stream)
	if err != nil {
		t.Errorf("SoapFormatter.Generate() error = %v", err)
	}
	if len(result) == 0 {
		t.Errorf("SoapFormatter.Generate() returned empty result")
	}
	// Should contain SOAP-ENV:Envelope
	if !containsString(result, "SOAP-ENV:Envelope") {
		t.Errorf("SoapFormatter output should contain SOAP-ENV:Envelope")
	}
}

// TestJsonNetFormatter tests the JsonNetFormatter
func TestJsonNetFormatter(t *testing.T) {
	// Create a test ObjectDataProvider
	chain := &gadgetchains.ObjectDataProvider{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Fatalf("Failed to generate test stream: %v", err)
	}

	formatter := &JsonNetFormatter{}
	result, err := formatter.Generate(stream)
	if err != nil {
		t.Errorf("JsonNetFormatter.Generate() error = %v", err)
	}
	if len(result) == 0 {
		t.Errorf("JsonNetFormatter.Generate() returned empty result")
	}
	// Should contain JSON structure markers
	if !containsString(result, "$type") {
		t.Errorf("JsonNetFormatter output should contain $type marker")
	}
}

// TestJsonNetFormatterWithWrongType tests JsonNetFormatter with wrong stream type
func TestJsonNetFormatterWithWrongType(t *testing.T) {
	// Create a wrong type of stream
	chain := &gadgetchains.TextFormattingRunProperties{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Fatalf("Failed to generate test stream: %v", err)
	}

	formatter := &JsonNetFormatter{}
	_, err = formatter.Generate(stream)
	if err == nil {
		t.Errorf("JsonNetFormatter should return error for non-ObjectDataProviderObject stream")
	}
}

// Helper function to check if byte slice contains a string
func containsString(data []byte, s string) bool {
	str := string(data)
	for i := 0; i < len(str)-len(s)+1; i++ {
		if str[i:i+len(s)] == s {
			return true
		}
	}
	return false
}
