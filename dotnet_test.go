package main

import (
	"bytes"
	"fmt"
	"github.com/esonhugh/ysoysoserial.net/dotnet"
	"github.com/esonhugh/ysoysoserial.net/dotnet/formatters"
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
	"os/exec"
	"testing"
)

func TestAgainstRubyImplementation(t *testing.T) {
	testCases := []struct {
		cmd         string
		gadgetChain gadgetchains.GadgetChainType
		formatter   formatters.FormatterType
	}{
		{"calc", "TextFormattingRunProperties", "BinaryFormatter"},
		{"calc", "TextFormattingRunProperties", "LosFormatter"},
		{"calc", "TypeConfuseDelegate", "BinaryFormatter"},
		{"calc", "ClaimsPrincipal", "BinaryFormatter"},
		{"calc", "WindowsIdentity", "BinaryFormatter"},
		{"calc", "DataSet", "BinaryFormatter"},
		{"calc", "DataSetTypeSpoof", "BinaryFormatter"},
		{"calc", "ObjectDataProvider", "JsonNetFormatter"},
		{"calc", "TextFormattingRunProperties", "SoapFormatter"},
		{"whoami", "TypeConfuseDelegate", "BinaryFormatter"},
	}

	for _, tc := range testCases {
		t.Run(fmt.Sprintf("%s-%s-%s", tc.cmd, tc.gadgetChain, tc.formatter), func(t *testing.T) {
			// Generate payload using Go implementation
			goOutput, err := dotnet.Generate(tc.cmd, gadgetchains.GadgetChainType(tc.gadgetChain), formatters.FormatterType(tc.formatter))
			if err != nil {
				t.Fatalf("Go implementation failed: %v", err)
			}

			// Generate payload using Ruby implementation
			cmd := exec.Command("ruby", "test_runner.rb", tc.cmd, string(tc.gadgetChain), string(tc.formatter))
			var rubyOutput bytes.Buffer
			var stderr bytes.Buffer
			cmd.Stdout = &rubyOutput
			cmd.Stderr = &stderr
			err = cmd.Run()
			if err != nil {
				t.Fatalf("Ruby script execution failed: %v\nStderr: %s", err, stderr.String())
			}

			// Compare the outputs
			if !bytes.Equal(goOutput, rubyOutput.Bytes()) {
				t.Errorf("Outputs do not match for %s/%s", tc.formatter, tc.gadgetChain)
				t.Logf("Go output:\n%x", goOutput)
				t.Logf("Ruby output:\n%x", rubyOutput.Bytes())
				t.Logf("Go output string:\n%s", string(goOutput))
				t.Logf("Ruby output string:\n%s", rubyOutput.String())
			} else {
				t.Logf("Outputs match for %s/%s", tc.formatter, tc.gadgetChain)
				t.Logf("Go Payload:\n%v\nRuby Payload:\n%v", string(goOutput), rubyOutput.String())
			}
		})
	}
}
