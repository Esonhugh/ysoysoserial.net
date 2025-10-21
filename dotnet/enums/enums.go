package enums

//
// .NET Serialization Enumerations
//

type BinaryArrayTypeEnum int

const (
	// see: https://learn.microsoft.com/en-us/openspecs/windows_protocols/ms-nrbf/4dbbf3a8-6bc4-4dfc-aa7e-36a35be6ff58
	BinaryArrayType_Single BinaryArrayTypeEnum = 0
	Jagged                 BinaryArrayTypeEnum = 1
	Rectangular            BinaryArrayTypeEnum = 2
	SingleOffset           BinaryArrayTypeEnum = 3
	JaggedOffset           BinaryArrayTypeEnum = 4
	RectangularOffset      BinaryArrayTypeEnum = 5
)

type BinaryTypeEnum byte

const (
	// see: https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-nrbf/054e5c58-be21-4c86-b1c3-f6d3ce17ec72
	Primitive         BinaryTypeEnum = 0
	BinaryType_String BinaryTypeEnum = 1
	Object            BinaryTypeEnum = 2
	SystemClass       BinaryTypeEnum = 3
	Class             BinaryTypeEnum = 4
	ObjectArray       BinaryTypeEnum = 5
	StringArray       BinaryTypeEnum = 6
	PrimitiveArray    BinaryTypeEnum = 7
)

type PrimitiveTypeEnum byte

const (
	// see: https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-nrbf/4e77849f-89e3-49db-8fb9-e77ee4bc7214
	Boolean              PrimitiveTypeEnum = 1
	Byte                 PrimitiveTypeEnum = 2
	Char                 PrimitiveTypeEnum = 3
	Decimal              PrimitiveTypeEnum = 5
	Double               PrimitiveTypeEnum = 6
	Int16                PrimitiveTypeEnum = 7
	Int32                PrimitiveTypeEnum = 8
	Int64                PrimitiveTypeEnum = 9
	SByte                PrimitiveTypeEnum = 10
	PrimitiveType_Single PrimitiveTypeEnum = 11
	TimeSpan             PrimitiveTypeEnum = 12
	DateTime             PrimitiveTypeEnum = 13
	UInt16               PrimitiveTypeEnum = 14
	UInt32               PrimitiveTypeEnum = 15
	UInt64               PrimitiveTypeEnum = 16
	Null                 PrimitiveTypeEnum = 17
	PrimitiveType_String PrimitiveTypeEnum = 18
)

type RecordTypeEnum byte

const (
	// see: https://docs.microsoft.com/en-us/openspecs/windows_protocols/ms-nrbf/954a0657-b901-4813-9398-4ec732fe8b32
	SerializedStreamHeader         RecordTypeEnum = 0
	ClassWithId                    RecordTypeEnum = 1
	SystemClassWithMembers         RecordTypeEnum = 2
	ClassWithMembers               RecordTypeEnum = 3
	SystemClassWithMembersAndTypes RecordTypeEnum = 4
	ClassWithMembersAndTypes       RecordTypeEnum = 5
	BinaryObjectString             RecordTypeEnum = 6
	BinaryArray                    RecordTypeEnum = 7
	MemberPrimitiveTyped           RecordTypeEnum = 8
	MemberReference                RecordTypeEnum = 9
	ObjectNull                     RecordTypeEnum = 10
	MessageEnd                     RecordTypeEnum = 11
	BinaryLibrary                  RecordTypeEnum = 12
	ObjectNullMultiple256          RecordTypeEnum = 13
	ObjectNullMultiple             RecordTypeEnum = 14
	ArraySinglePrimitive           RecordTypeEnum = 15
	ArraySingleObject              RecordTypeEnum = 16
	ArraySingleString              RecordTypeEnum = 17
	MethodCall                     RecordTypeEnum = 21
	MethodReturn                   RecordTypeEnum = 22
)
