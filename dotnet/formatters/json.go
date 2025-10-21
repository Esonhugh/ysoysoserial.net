package formatters

import (
	"encoding/json"
	"fmt"
	"github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"
)

type JsonNetFormatter struct{}

func (f *JsonNetFormatter) Generate(stream gadgetchains.ISerializedStream) ([]byte, error) {
	s, ok := stream.(*gadgetchains.ObjectDataProviderObject)
	if !ok {
		return nil, fmt.Errorf("stream is not supported by this formatter")
	}
	bytes, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return append(bytes, '\n'), nil
}
