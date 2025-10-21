package common

import (
	"bytes"
	"encoding/binary"
)

// see: https://github.com/microsoft/referencesource/blob/3b1eaf5203992df69de44c783a3eda37d3d4cd10/mscorlib/system/io/binarywriter.cs#L300
func Encode7BitInt(val int64) []byte {
	if val == 0 {
		return []byte{0}
	}

	buff := make([]byte, 0, 4)
	uv := uint64(val)
	for uv >= 0x80 {
		buff = append(buff, byte(uv|0x80))
		uv >>= 7
	}
	buff = append(buff, byte(uv))
	return buff
}

func Write7BitInt(buf *bytes.Buffer, val int64) {
	buf.Write(Encode7BitInt(val))
}

func WriteLengthPrefixedString(buf *bytes.Buffer, s string) {
	Write7BitInt(buf, int64(len(s)))
	buf.WriteString(s)
}

func WriteByte(buf *bytes.Buffer, b byte) {
	buf.WriteByte(b)
}

func WriteInt32(buf *bytes.Buffer, val int32) {
	binary.Write(buf, binary.LittleEndian, val)
}

func WriteInt64(buf *bytes.Buffer, val int64) {
	binary.Write(buf, binary.LittleEndian, val)
}

func WriteUInt16(buf *bytes.Buffer, val uint16) {
	binary.Write(buf, binary.LittleEndian, val)
}

func WriteDouble(buf *bytes.Buffer, val float64) {
	binary.Write(buf, binary.LittleEndian, val)
}

func WriteBoolean(buf *bytes.Buffer, val bool) {
	if val {
		buf.WriteByte(1)
	} else {
		buf.WriteByte(0)
	}
}
