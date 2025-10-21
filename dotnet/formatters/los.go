package formatters

import (
	"github.com/esonhugh/ysoysoserial.net/dotnet/common"
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
)

type LosFormatter struct{}

const TOKEN_BINARY_SERIALIZED = 50

func (f *LosFormatter) Generate(stream gadgetchains.ISerializedStream) ([]byte, error) {
	streamBytes := stream.GetStream().ToBytes()
	var formatted []byte
	formatted = append(formatted, 0xff, 1, TOKEN_BINARY_SERIALIZED)
	formatted = append(formatted, common.Encode7BitInt(int64(len(streamBytes)))...)
	formatted = append(formatted, streamBytes...)
	formatted = append(formatted, '\n')
	return formatted, nil
}
