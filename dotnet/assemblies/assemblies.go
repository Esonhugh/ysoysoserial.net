package assemblies

import "fmt"

// see:
//   - https://docs.microsoft.com/en-us/dotnet/standard/assembly/
//   - https://docs.microsoft.com/en-us/dotnet/framework/migration-guide/versions-and-dependencies
//   - https://docs.microsoft.com/en-us/dotnet/standard/assembly/reference-strong-named
type StrongName struct {
	Name           string
	Version        string
	PublicKeyToken string
	Culture        string
}

func (sn *StrongName) String() string {
	return fmt.Sprintf("%s, Version=%s, Culture=%s, PublicKeyToken=%s", sn.Name, sn.Version, sn.Culture, sn.PublicKeyToken)
}

func (sn *StrongName) QualifiedName(typeName string) *QualifiedName {
	return &QualifiedName{
		Name:     typeName,
		Assembly: sn,
	}
}

// see: https://docs.microsoft.com/en-us/dotnet/api/system.type.assemblyqualifiedname
type QualifiedName struct {
	Name     string
	Assembly *StrongName
}

func (qn *QualifiedName) String() string {
	return fmt.Sprintf("%s, %s", qn.Name, qn.Assembly)
}

var Versions = map[string]map[string]*StrongName{
	"4.0.0.0": {
		"mscorlib":                     {Name: "mscorlib", Version: "4.0.0.0", PublicKeyToken: "b77a5c561934e089", Culture: "neutral"},
		"System":                       {Name: "System", Version: "4.0.0.0", PublicKeyToken: "b77a5c561934e089", Culture: "neutral"},
		"System.Configuration.Install": {Name: "System.Configuration.Install", Version: "4.0.0.0", PublicKeyToken: "b03f5f7f11d50a3a", Culture: "neutral"},
		"System.Data":                  {Name: "System.Data", Version: "4.0.0.0", PublicKeyToken: "b77a5c561934e089", Culture: "neutral"},
	},
}
