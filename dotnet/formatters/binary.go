package formatters

import "github.com/esonhugh/ysoysoserial.net/dotnet/gadgetchains"

type BinaryFormatter struct{}

func (f *BinaryFormatter) Generate(stream gadgetchains.ISerializedStream) ([]byte, error) {
	return append(stream.GetStream().ToBytes(), '\n'), nil
}
