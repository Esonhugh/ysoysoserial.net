package gadgetchains

import (
	"testing"
)

// TestTextFormattingRunProperties tests the TextFormattingRunProperties gadget chain
func TestTextFormattingRunProperties(t *testing.T) {
	chain := &TextFormattingRunProperties{}
	stream, err := chain.Generate("calc")
	if err != nil {
		t.Errorf("TextFormattingRunProperties.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("TextFormattingRunProperties.Generate() returned nil stream")
	}
	if stream.GetStream() == nil {
		t.Errorf("TextFormattingRunProperties.GetStream() returned nil")
	}
}

// TestTypeConfuseDelegate tests the TypeConfuseDelegate gadget chain
func TestTypeConfuseDelegate(t *testing.T) {
	chain := &TypeConfuseDelegate{}
	stream, err := chain.Generate("whoami")
	if err != nil {
		t.Errorf("TypeConfuseDelegate.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("TypeConfuseDelegate.Generate() returned nil stream")
	}
	if stream.GetStream() == nil {
		t.Errorf("TypeConfuseDelegate.GetStream() returned nil")
	}
}

// TestClaimsPrincipal tests the ClaimsPrincipal gadget chain
func TestClaimsPrincipal(t *testing.T) {
	chain := &ClaimsPrincipal{}
	stream, err := chain.Generate("cmd")
	if err != nil {
		t.Errorf("ClaimsPrincipal.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("ClaimsPrincipal.Generate() returned nil stream")
	}
	if stream.GetStream() == nil {
		t.Errorf("ClaimsPrincipal.GetStream() returned nil")
	}
}

// TestWindowsIdentity tests the WindowsIdentity gadget chain
func TestWindowsIdentity(t *testing.T) {
	chain := &WindowsIdentity{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Errorf("WindowsIdentity.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("WindowsIdentity.Generate() returned nil stream")
	}
	if stream.GetStream() == nil {
		t.Errorf("WindowsIdentity.GetStream() returned nil")
	}
}

// TestDataSet tests the DataSet gadget chain
func TestDataSet(t *testing.T) {
	chain := &DataSet{}
	stream, err := chain.Generate("ls")
	if err != nil {
		t.Errorf("DataSet.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("DataSet.Generate() returned nil stream")
	}
	if stream.GetStream() == nil {
		t.Errorf("DataSet.GetStream() returned nil")
	}
}

// TestDataSetTypeSpoof tests the DataSetTypeSpoof gadget chain
func TestDataSetTypeSpoof(t *testing.T) {
	chain := &DataSetTypeSpoof{}
	stream, err := chain.Generate("test")
	if err != nil {
		t.Errorf("DataSetTypeSpoof.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("DataSetTypeSpoof.Generate() returned nil stream")
	}
	if stream.GetStream() == nil {
		t.Errorf("DataSetTypeSpoof.GetStream() returned nil")
	}
}

// TestObjectDataProvider tests the ObjectDataProvider gadget chain
func TestObjectDataProvider(t *testing.T) {
	chain := &ObjectDataProvider{}
	stream, err := chain.Generate("calc")
	if err != nil {
		t.Errorf("ObjectDataProvider.Generate() error = %v", err)
	}
	if stream == nil {
		t.Errorf("ObjectDataProvider.Generate() returned nil stream")
	}
	// ObjectDataProvider returns a special object, not a SerializedStream
	obj, ok := stream.(*ObjectDataProviderObject)
	if !ok {
		t.Errorf("ObjectDataProvider should return ObjectDataProviderObject")
	}
	if obj.Type == "" {
		t.Errorf("ObjectDataProviderObject.Type should not be empty")
	}
	if obj.MethodName != "Start" {
		t.Errorf("ObjectDataProviderObject.MethodName = %s, want Start", obj.MethodName)
	}
}

// TestGadgetChainsRegistry tests that all gadget chains are registered
func TestGadgetChainsRegistry(t *testing.T) {
	expectedChains := []GadgetChainType{
		GADGET_CHAIN_TEXTFORMATTINGRUNPROPERTIES,
		GADGET_CHAIN_OBJECTDATAPROVIDER,
		GADGET_CHAIN_TYPECONFUSEDELEGATE,
		GADGET_CHAIN_CLAIMSPRINCIPAL,
		GADGET_CHAIN_WINDOWSIDENTITY,
		GADGET_CHAIN_DATASET,
		GADGET_CHAIN_DATASETTYPESPOOF,
	}

	for _, name := range expectedChains {
		if _, ok := GadgetChains[name]; !ok {
			t.Errorf("GadgetChain %s not registered", name)
		}
	}
}
