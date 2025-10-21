package types

import (
	"bytes"
	"github.com/esonhugh/ysoysoserial.net/dotnet/common"
	"github.com/esonhugh/ysoysoserial.net/dotnet/enums"
)

type ClassInfo struct {
	ObjId       int32
	Name        string
	MemberNames []string
}

func (c *ClassInfo) Write(buf *bytes.Buffer) {
	common.WriteInt32(buf, c.ObjId)
	common.WriteLengthPrefixedString(buf, c.Name)
	common.WriteInt32(buf, int32(len(c.MemberNames)))
	for _, name := range c.MemberNames {
		common.WriteLengthPrefixedString(buf, name)
	}
}

type MemberTypeInfo struct {
	BinaryTypeEnums []enums.BinaryTypeEnum
	AdditionalInfos []interface{}
}

func (m *MemberTypeInfo) Write(buf *bytes.Buffer) {
	for _, bte := range m.BinaryTypeEnums {
		common.WriteByte(buf, byte(bte))
	}
	for _, info := range m.AdditionalInfos {
		switch v := info.(type) {
		case enums.PrimitiveTypeEnum:
			common.WriteByte(buf, byte(v))
		case string:
			common.WriteLengthPrefixedString(buf, v)
		case *ClassTypeInfo:
			v.Write(buf)
		case enums.BinaryTypeEnum:
			common.WriteByte(buf, byte(v))
		default:
			panic("unsupported type in AdditionalInfos")
		}
	}
}

type ClassTypeInfo struct {
	TypeName  string
	LibraryId int32
}

func (c *ClassTypeInfo) Write(buf *bytes.Buffer) {
	common.WriteLengthPrefixedString(buf, c.TypeName)
	common.WriteInt32(buf, c.LibraryId)
}
