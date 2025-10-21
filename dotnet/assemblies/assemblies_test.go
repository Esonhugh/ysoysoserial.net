package assemblies

import (
	"testing"
)

// TestStrongNameString tests the String method of StrongName
func TestStrongNameString(t *testing.T) {
	sn := StrongName{
		Name:           "mscorlib",
		Version:        "4.0.0.0",
		Culture:        "neutral",
		PublicKeyToken: "b77a5c561934e089",
	}

	expected := "mscorlib, Version=4.0.0.0, Culture=neutral, PublicKeyToken=b77a5c561934e089"
	result := sn.String()

	if result != expected {
		t.Errorf("StrongName.String() = %s, want %s", result, expected)
	}
}

// TestStrongNameQualifiedName tests the QualifiedName method
func TestStrongNameQualifiedName(t *testing.T) {
	sn := &StrongName{
		Name:           "System.Data",
		Version:        "4.0.0.0",
		Culture:        "neutral",
		PublicKeyToken: "b77a5c561934e089",
	}

	typeName := "System.Data.DataSet"
	expected := "System.Data.DataSet, System.Data, Version=4.0.0.0, Culture=neutral, PublicKeyToken=b77a5c561934e089"
	result := sn.QualifiedName(typeName).String()

	if result != expected {
		t.Errorf("StrongName.QualifiedName().String() = %s, want %s", result, expected)
	}
}

// TestQualifiedNameString tests the QualifiedName String method
func TestQualifiedNameString(t *testing.T) {
	sn := &StrongName{
		Name:           "mscorlib",
		Version:        "4.0.0.0",
		Culture:        "neutral",
		PublicKeyToken: "b77a5c561934e089",
	}

	qn := &QualifiedName{
		Name:     "System.String",
		Assembly: sn,
	}

	expected := "System.String, mscorlib, Version=4.0.0.0, Culture=neutral, PublicKeyToken=b77a5c561934e089"
	result := qn.String()

	if result != expected {
		t.Errorf("QualifiedName.String() = %s, want %s", result, expected)
	}
}

// TestVersionsRegistry tests that versions are properly registered
func TestVersionsRegistry(t *testing.T) {
	// Check that version 4.0.0.0 exists
	if _, ok := Versions["4.0.0.0"]; !ok {
		t.Errorf("Version 4.0.0.0 not found in Versions registry")
	}

	// Check that common assemblies exist
	expectedAssemblies := []string{"mscorlib", "System", "System.Data"}
	for _, name := range expectedAssemblies {
		if _, ok := Versions["4.0.0.0"][name]; !ok {
			t.Errorf("Assembly %s not found in version 4.0.0.0", name)
		}
	}
}

// TestMscorlibAssembly tests mscorlib assembly properties
func TestMscorlibAssembly(t *testing.T) {
	mscorlib := Versions["4.0.0.0"]["mscorlib"]

	if mscorlib.Name != "mscorlib" {
		t.Errorf("mscorlib.Name = %s, want mscorlib", mscorlib.Name)
	}

	if mscorlib.Version != "4.0.0.0" {
		t.Errorf("mscorlib.Version = %s, want 4.0.0.0", mscorlib.Version)
	}

	if mscorlib.PublicKeyToken != "b77a5c561934e089" {
		t.Errorf("mscorlib.PublicKeyToken incorrect")
	}
}
