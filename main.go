package main

import (
	"errors"
	"fmt"
	"github.com/esonhugh/ysoysoserial.net/dotnet"
	"github.com/esonhugh/ysoysoserial.net/dotnet/formatters"
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
	"github.com/spf13/cobra"
	"maps"
	"slices"
	"strings"
)

var Options struct {
	GadgetChain string
	gadgetChain gadgetchains.GadgetChainType
	Formatter   string
	formatter   formatters.FormatterType
	Command     string
}

var (
	gadgetChains = map[string]gadgetchains.GadgetChainType{
		"text_formatting_run_properties": gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES,
		"object_data_provider":           gadgetchains.GADGET_CHAIN_OBJECTDATAPROVIDER,
		"type_confuse_delegate":          gadgetchains.GADGET_CHAIN_TYPECONFUSEDELEGATE,
		"claims_principal":               gadgetchains.GADGET_CHAIN_CLAIMSPRINCIPAL,
		"windows_identity":               gadgetchains.GADGET_CHAIN_WINDOWSIDENTITY,
		"dataset":                        gadgetchains.GADGET_CHAIN_DATASET,
		"dataset_type_spoof":             gadgetchains.GADGET_CHAIN_DATASETTYPESPOOF,
	}
	formattersMap = map[string]formatters.FormatterType{
		"bin":  formatters.FORMATTER_BINARY,
		"json": formatters.FORMATTER_JSONNET,
		"los":  formatters.FORMATTER_LOS,
		"soap": formatters.FORMATTER_SOAP,
	}
)

func init() {
	YsoSerialCommand.PersistentFlags().StringVarP(
		&Options.GadgetChain, "gadget", "g", "text_formatting_run_properties", "Gadget chain to use, available: "+
			strings.Join(slices.Collect(maps.Keys(gadgetChains)), ", "))

	YsoSerialCommand.PersistentFlags().StringVarP(&Options.Formatter, "formatter", "f", "bin", "Formatter to use, available: "+
		strings.Join(slices.Collect(maps.Keys(formattersMap)), ", "))
	YsoSerialCommand.PersistentFlags().StringVarP(&Options.Command, "command", "c", "", "Command to execute (required)")
	YsoSerialCommand.MarkPersistentFlagRequired("command")
}

var YsoSerialCommand = &cobra.Command{
	Use:   "ysoserial.net",
	Short: "ysoserial.net is a tool for generating payloads that exploit unsafe deserialization in .NET applications.",
	Long: `ysoserial.net is a tool for generating payloads that exploit unsafe deserialization in .NET applications.
It supports various gadget chains and serialization formats to create malicious payloads for security testing purposes.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var ok bool
		Options.gadgetChain, ok = gadgetChains[Options.GadgetChain]
		if !ok {
			return errors.New("gadget chain " + Options.GadgetChain + " not available")
		}
		Options.formatter = formattersMap[Options.Formatter]
		if !ok {
			return errors.New("formatter " + Options.Formatter + " not available")
		}
		return nil
	},
	Run: func(cmd *cobra.Command, args []string) {
		bytes, err := dotnet.Generate(Options.Command, Options.gadgetChain, Options.formatter)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		fmt.Println(string(bytes))
	},
}

func main() {
	if err := YsoSerialCommand.Execute(); err != nil {
		fmt.Println("Error:", err)
	}
}
