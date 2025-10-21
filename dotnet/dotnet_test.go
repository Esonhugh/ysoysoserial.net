package dotnet

import (
	"github.com/esonhugh/ysoysoserial.net/dotnet/formatters"
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
	"testing"
)

// TestGenerate tests the main Generate function with various combinations
func TestGenerate(t *testing.T) {
	testCases := []struct {
		name        string
		cmd         string
		gadgetChain gadgetchains.GadgetChainType
		formatter   formatters.FormatterType
		shouldError bool
	}{
		{
			name:        "Valid TextFormattingRunProperties with BinaryFormatter",
			cmd:         "calc",
			gadgetChain: gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES,
			formatter:   formatters.FORMATTER_BINARY,
			shouldError: false,
		},
		{
			name:        "Valid TypeConfuseDelegate with BinaryFormatter",
			cmd:         "whoami",
			gadgetChain: gadgetchains.GADGET_CHAIN_TYPECONFUSEDELEGATE,
			formatter:   formatters.FORMATTER_BINARY,
			shouldError: false,
		},
		{
			name:        "Valid ObjectDataProvider with JsonNetFormatter",
			cmd:         "ls",
			gadgetChain: gadgetchains.GADGET_CHAIN_OBJECTDATAPROVIDER,
			formatter:   formatters.FORMATTER_JSONNET,
			shouldError: false,
		},
		{
			name:        "Invalid gadget chain",
			cmd:         "test",
			gadgetChain: gadgetchains.GadgetChainType("NonExistentChain"),
			formatter:   formatters.FORMATTER_BINARY,
			shouldError: true,
		},
		{
			name:        "Invalid formatter",
			cmd:         "test",
			gadgetChain: gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES,
			formatter:   formatters.FormatterType("NonExistentFormatter"),
			shouldError: true,
		},
		{
			name:        "Empty gadget chain uses default",
			cmd:         "test",
			gadgetChain: gadgetchains.GadgetChainType(""),
			formatter:   formatters.FORMATTER_BINARY,
			shouldError: false,
		},
		{
			name:        "Empty formatter uses default",
			cmd:         "test",
			gadgetChain: gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES,
			formatter:   formatters.FormatterType(""),
			shouldError: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := Generate(tc.cmd, tc.gadgetChain, tc.formatter)
			if tc.shouldError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if len(result) == 0 {
					t.Errorf("Expected non-empty result")
				}
			}
		})
	}
}

// TestGenerateGadgetChain tests the gadget chain generation
func TestGenerateGadgetChain(t *testing.T) {
	testCases := []struct {
		name        string
		cmd         string
		gadgetChain gadgetchains.GadgetChainType
		shouldError bool
	}{
		{
			name:        "Valid TextFormattingRunProperties",
			cmd:         "calc",
			gadgetChain: gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES,
			shouldError: false,
		},
		{
			name:        "Valid TypeConfuseDelegate",
			cmd:         "calc",
			gadgetChain: gadgetchains.GADGET_CHAIN_TYPECONFUSEDELEGATE,
			shouldError: false,
		},
		{
			name:        "Invalid gadget chain",
			cmd:         "calc",
			gadgetChain: gadgetchains.GadgetChainType("InvalidChain"),
			shouldError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := generateGadgetChain(tc.cmd, tc.gadgetChain)
			if tc.shouldError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if result == nil {
					t.Errorf("Expected non-nil result")
				}
			}
		})
	}
}

// TestGenerateFormatted tests the formatter generation
func TestGenerateFormatted(t *testing.T) {
	// First generate a valid stream
	stream, err := generateGadgetChain("calc", gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES)
	if err != nil {
		t.Fatalf("Failed to generate test stream: %v", err)
	}

	testCases := []struct {
		name        string
		formatter   formatters.FormatterType
		shouldError bool
	}{
		{
			name:        "Valid BinaryFormatter",
			formatter:   formatters.FORMATTER_BINARY,
			shouldError: false,
		},
		{
			name:        "Valid LosFormatter",
			formatter:   formatters.FORMATTER_LOS,
			shouldError: false,
		},
		{
			name:        "Valid SoapFormatter",
			formatter:   formatters.FORMATTER_SOAP,
			shouldError: false,
		},
		{
			name:        "Invalid formatter",
			formatter:   formatters.FormatterType("InvalidFormatter"),
			shouldError: true,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			result, err := generateFormatted(stream, tc.formatter)
			if tc.shouldError {
				if err == nil {
					t.Errorf("Expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("Unexpected error: %v", err)
				}
				if len(result) == 0 {
					t.Errorf("Expected non-empty result")
				}
			}
		})
	}
}
