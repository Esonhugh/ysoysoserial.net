package gadgetchains

import (
	"github.com/esonhugh/ysoysoserial.net/dotnet/types"
)

type ISerializedStream interface {
	GetStream() *types.SerializedStream
}

type GadgetChain interface {
	Generate(cmd string) (ISerializedStream, error)
}

type GadgetChainType string

const (
	GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES GadgetChainType = "TextFormattingRunProperties"
	GADGET_CHAIN_OBJECTDATAPROVIDER          GadgetChainType = "ObjectDataProvider"
	GADGET_CHAIN_TYPECONFUSEDELEGATE         GadgetChainType = "TypeConfuseDelegate"
	GADGET_CHAIN_CLAIMSPRINCIPAL             GadgetChainType = "ClaimsPrincipal"
	GADGET_CHAIN_WINDOWSIDENTITY             GadgetChainType = "WindowsIdentity"
	GADGET_CHAIN_DATASET                     GadgetChainType = "DataSet"
	GADGET_CHAIN_DATASETTYPESPOOF            GadgetChainType = "DataSetTypeSpoof"
)

var GadgetChains = map[GadgetChainType]GadgetChain{
	GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES: &TextFormattingRunProperties{},
	GADGET_CHAIN_OBJECTDATAPROVIDER:          &ObjectDataProvider{},
	GADGET_CHAIN_TYPECONFUSEDELEGATE:         &TypeConfuseDelegate{},
	GADGET_CHAIN_CLAIMSPRINCIPAL:             &ClaimsPrincipal{},
	GADGET_CHAIN_WINDOWSIDENTITY:             &WindowsIdentity{},
	GADGET_CHAIN_DATASET:                     &DataSet{},
	GADGET_CHAIN_DATASETTYPESPOOF:            &DataSetTypeSpoof{},
}
