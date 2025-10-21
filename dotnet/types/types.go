package types

import (
	"bytes"
	"github.com/esonhugh/ysoysoserial.net/dotnet/enums"
)

type Record interface {
	Write(buf *bytes.Buffer)
	GetRecordType() enums.RecordTypeEnum
}

type SerializedStream struct {
	Records []Record
	objects map[int32]interface{}
}

func NewSerializedStream() *SerializedStream {
	return &SerializedStream{
		objects: make(map[int32]interface{}),
	}
}

func (s *SerializedStream) AddRecord(records ...Record) {
	s.Records = append(s.Records, records...)
}

func (s *SerializedStream) SetObject(id int32, obj interface{}) {
	s.objects[id] = obj
}

func (s *SerializedStream) GetObject(id int32) interface{} {
	return s.objects[id]
}

func (s *SerializedStream) Write(buf *bytes.Buffer) {
	for _, r := range s.Records {
		r.Write(buf)
	}
}

func (s *SerializedStream) ToBytes() []byte {
	var buf bytes.Buffer
	s.Write(&buf)
	return buf.Bytes()
}
