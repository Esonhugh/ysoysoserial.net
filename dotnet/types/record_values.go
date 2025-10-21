package types

import (
	"bytes"
	"github.com/esonhugh/ysoysoserial.net/dotnet/common"
	"github.com/esonhugh/ysoysoserial.net/dotnet/enums"
)

type SerializationHeaderRecord struct {
	RootId       int32
	HeaderId     int32
	MajorVersion int32
	MinorVersion int32
}

func (r *SerializationHeaderRecord) GetRecordType() enums.RecordTypeEnum {
	return enums.SerializedStreamHeader
}

func (r *SerializationHeaderRecord) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	common.WriteInt32(buf, r.RootId)
	common.WriteInt32(buf, r.HeaderId)
	common.WriteInt32(buf, r.MajorVersion)
	common.WriteInt32(buf, r.MinorVersion)
}

type BinaryLibrary struct {
	LibraryId   int32
	LibraryName string
}

func (r *BinaryLibrary) GetRecordType() enums.RecordTypeEnum {
	return enums.BinaryLibrary
}

func (r *BinaryLibrary) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	common.WriteInt32(buf, r.LibraryId)
	common.WriteLengthPrefixedString(buf, r.LibraryName)
}

type ClassWithMembersAndTypes struct {
	ClassInfo      *ClassInfo
	MemberTypeInfo *MemberTypeInfo
	LibraryId      int32
	MemberValues   []interface{}
}

func (r *ClassWithMembersAndTypes) GetRecordType() enums.RecordTypeEnum {
	return enums.ClassWithMembersAndTypes
}

func (r *ClassWithMembersAndTypes) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	r.ClassInfo.Write(buf)
	r.MemberTypeInfo.Write(buf)
	common.WriteInt32(buf, r.LibraryId)
	writeMemberValues(buf, r.MemberValues, r.MemberTypeInfo)
}

type SystemClassWithMembersAndTypes struct {
	ClassInfo      *ClassInfo
	MemberTypeInfo *MemberTypeInfo
	MemberValues   []interface{}
}

func (r *SystemClassWithMembersAndTypes) GetRecordType() enums.RecordTypeEnum {
	return enums.SystemClassWithMembersAndTypes
}

func (r *SystemClassWithMembersAndTypes) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	r.ClassInfo.Write(buf)
	r.MemberTypeInfo.Write(buf)
	writeMemberValues(buf, r.MemberValues, r.MemberTypeInfo)
}

type BinaryObjectString struct {
	ObjId  int32
	String string
}

func (r *BinaryObjectString) GetRecordType() enums.RecordTypeEnum {
	return enums.BinaryObjectString
}

func (r *BinaryObjectString) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	common.WriteInt32(buf, r.ObjId)
	common.WriteLengthPrefixedString(buf, r.String)
}

type MemberReference struct {
	IdRef int32
}

func (r *MemberReference) GetRecordType() enums.RecordTypeEnum {
	return enums.MemberReference
}

func (r *MemberReference) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	common.WriteInt32(buf, r.IdRef)
}

type ObjectNull struct {
}

func (r *ObjectNull) GetRecordType() enums.RecordTypeEnum {
	return enums.ObjectNull
}

func (r *ObjectNull) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
}

type MessageEnd struct {
}

func (r *MessageEnd) GetRecordType() enums.RecordTypeEnum {
	return enums.MessageEnd
}

func (r *MessageEnd) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
}

type ArraySingleString struct {
	ArrayInfo *ArrayInfo
	Members   []Record
}

func (r *ArraySingleString) GetRecordType() enums.RecordTypeEnum {
	return enums.ArraySingleString
}

func (r *ArraySingleString) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	r.ArrayInfo.Write(buf)
	for _, member := range r.Members {
		member.Write(buf)
	}
}

type ArrayInfo struct {
	ObjId       int32
	MemberCount int32
}

func (a *ArrayInfo) Write(buf *bytes.Buffer) {
	common.WriteInt32(buf, a.ObjId)
	common.WriteInt32(buf, a.MemberCount)
}

type ClassWithId struct {
	ObjId        int32
	MetadataId   int32
	MemberValues []interface{}
	// These are needed to look up metadata from the stream
	Stream *SerializedStream
}

func (r *ClassWithId) GetRecordType() enums.RecordTypeEnum {
	return enums.ClassWithId
}

func (r *ClassWithId) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	common.WriteInt32(buf, r.ObjId)
	common.WriteInt32(buf, r.MetadataId)

	metaObj := r.Stream.GetObject(r.MetadataId)
	var memberTypeInfo *MemberTypeInfo

	switch v := metaObj.(type) {
	case *SystemClassWithMembersAndTypes:
		memberTypeInfo = v.MemberTypeInfo
	case *ClassWithMembersAndTypes:
		memberTypeInfo = v.MemberTypeInfo
	default:
		panic("unsupported metadata object type")
	}

	writeMemberValues(buf, r.MemberValues, memberTypeInfo)
}

type ArraySinglePrimitive struct {
	ArrayInfo         *ArrayInfo
	PrimitiveTypeEnum enums.PrimitiveTypeEnum
	Members           interface{}
}

func (r *ArraySinglePrimitive) GetRecordType() enums.RecordTypeEnum {
	return enums.ArraySinglePrimitive
}

func (r *ArraySinglePrimitive) Write(buf *bytes.Buffer) {
	common.WriteByte(buf, byte(r.GetRecordType()))
	r.ArrayInfo.Write(buf)
	common.WriteByte(buf, byte(r.PrimitiveTypeEnum))
	switch members := r.Members.(type) {
	case []byte:
		buf.Write(members)
	default:
		panic("unsupported primitive array type")
	}
}

func writeMemberValues(buf *bytes.Buffer, memberValues []interface{}, memberTypeInfo *MemberTypeInfo) {
	additionalInfoIndex := 0
	for i, member := range memberValues {
		bte := memberTypeInfo.BinaryTypeEnums[i]
		var additionalInfo interface{}
		if hasAdditionalInfo(bte) {
			additionalInfo = memberTypeInfo.AdditionalInfos[additionalInfoIndex]
			additionalInfoIndex++
		}

		if bte == enums.Primitive {
			pte := additionalInfo.(enums.PrimitiveTypeEnum)
			writePrimitive(buf, member, pte)
		} else {
			// It's a Record
			record := member.(Record)
			record.Write(buf)
		}
	}
}

func writePrimitive(buf *bytes.Buffer, val interface{}, pte enums.PrimitiveTypeEnum) {
	switch pte {
	case enums.Boolean:
		common.WriteBoolean(buf, val.(bool))
	case enums.Int32:
		common.WriteInt32(buf, val.(int32))
	case enums.Byte:
		common.WriteByte(buf, val.(byte))
	case enums.PrimitiveType_String:
		common.WriteLengthPrefixedString(buf, val.(string))
	// Add other primitive types as needed
	default:
		panic("unsupported primitive type")
	}
}

func hasAdditionalInfo(bte enums.BinaryTypeEnum) bool {
	switch bte {
	case enums.Primitive, enums.SystemClass, enums.Class, enums.PrimitiveArray:
		return true
	default:
		return false
	}
}
