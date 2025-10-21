package formatters

import (
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
)

type FormatterType string

const (
	FORMATTER_BINARY  FormatterType = "BinaryFormatter"
	FORMATTER_JSONNET               = "JsonNetFormatter"
	FORMATTER_LOS                   = "LosFormatter"
	FORMATTER_SOAP                  = "SoapFormatter"
)

type IFormatter interface {
	Generate(stream gadgetchains.ISerializedStream) ([]byte, error)
}

var Formatters = map[FormatterType]IFormatter{
	FORMATTER_BINARY:  &BinaryFormatter{},
	FORMATTER_JSONNET: &JsonNetFormatter{},
	FORMATTER_LOS:     &LosFormatter{},
	FORMATTER_SOAP:    &SoapFormatter{},
}
