// go2cs code converter defines `global using` statements here for imported type
// aliases as package references are encountered via `import' statements. Exported
// type aliases that need a `global using` declaration will be loaded from the
// referenced package by parsing its 'package_info.cs' source file and reading its
// defined `GoTypeAlias` attributes.

// Package name separator "dot" used in imported type aliases is extended Unicode
// character '\uA4F8' which is a valid character in a C# identifier name. This is
// used to simulate Go's package level type aliases since C# does not yet support
// importing type aliases at a namespace level.

// <ImportedTypeAliases>
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static go.go.yaml.@in.yaml.v3.yaml_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// For encountered type alias declarations, e.g., `type Table = map[string]int`,
// go2cs code converter will generate a `global using` statement for the alias in
// the converted source, e.g.: `global using Table = go.map<go.@string, nint>;`.
// Although scope of `global using` is available to all files in the project, all
// converted Go code for the project targets the same package, so `global using`
// statements will effectively have package level scope.

// Additionally, `GoTypeAlias` attributes will be generated here for exported type
// aliases. This allows the type alias to be imported and used from other packages
// when referenced.

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b616e63686f72205b5d627974653b20616c69617320626f6f6c7d", "yaml_emitter_t_anchor_data")]
[assembly: GoDynamicTypeLift("7374727563747b68616e646c65205b5d627974653b20737566666978205b5d627974657d", "yaml_emitter_t_tag_data")]
[assembly: GoDynamicTypeLift("7374727563747b6974656d735f64617461205b5d676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f6e6f64655f6974656d5f743b207374796c6520676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f73657175656e63655f7374796c655f747d", "yaml_node_t_sequence")]
[assembly: GoDynamicTypeLift("7374727563747b70616972735f64617461205b5d676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f6e6f64655f706169725f743b2070616972735f7374617274202a676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f6e6f64655f706169725f743b2070616972735f656e64202a676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f6e6f64655f706169725f743b2070616972735f746f70202a676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f6e6f64655f706169725f743b207374796c6520676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f6d617070696e675f7374796c655f747d", "yaml_node_t_mapping")]
[assembly: GoDynamicTypeLift("7374727563747b7265666572656e63657320696e743b20616e63686f7220696e743b2073657269616c697a656420626f6f6c7d", "yaml_emitter_t_anchors")]
[assembly: GoDynamicTypeLift("7374727563747b76616c7565205b5d627974653b206c656e67746820696e743b207374796c6520676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f7363616c61725f7374796c655f747d", "yaml_node_t_scalar")]
[assembly: GoDynamicTypeLift("7374727563747b76616c7565205b5d627974653b206d756c74696c696e6520626f6f6c3b20666c6f775f706c61696e5f616c6c6f77656420626f6f6c3b20626c6f636b5f706c61696e5f616c6c6f77656420626f6f6c3b2073696e676c655f71756f7465645f616c6c6f77656420626f6f6c3b20626c6f636b5f616c6c6f77656420626f6f6c3b207374796c6520676f2e79616d6c2e696e2f79616d6c2f76332e79616d6c5f7363616c61725f7374796c655f747d", "yaml_emitter_t_scalar_data")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<Node, IsZeroer>(Pointer = true)]
[assembly: GoImplement<TypeError, error>(Pointer = true)]
[assembly: GoImplement<keyList, sort_package.Interface>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Node))]
[assembly: GoFieldAccess(typeof(TypeError))]
[assembly: GoFieldAccess(typeof(decoder))]
[assembly: GoFieldAccess(typeof(encoder))]
[assembly: GoFieldAccess(typeof(parser))]
[assembly: GoFieldAccess(typeof(structInfo))]
[assembly: GoFieldAccess(typeof(yaml_comment_t))]
[assembly: GoFieldAccess(typeof(yaml_simple_key_t))]
[assembly: GoFieldAccess(typeof(yaml_tag_directive_t))]
[assembly: GoFieldAccess(typeof(yaml_token_t))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/apic.go", "apic.cs", "AB86iIKClIKUgoKUgqiCuKiCqLKClIKCqKKogoKUgoKogoKUgqiCgpSoggAIFIKoooKqooKoooKUgqiCgpSCqIKClKiCqIKClKiCgpSogqiCAAK0AYLegsyMAAcSgt6CuKiCAAgSqILuqIKmqIIACBSCzII=")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/decode.go", "decode.cs", "AClSgoKClIKUgqaCgoKUgqaigpSCgqaigpSqooKCpoKUgoKUgqqigpqClKaCgoKChIKUgoSCpoKUgoKUlKaigoK4ooKUpKSkpKaktNiCgoKCgoKCgpTcgoKCgoKUpqKCgqaigoKCgoKUgqaigoKClIKmooKClLS0tLSCgoKCgqaUgoKCgqaigoKUgoKClIKCgqaigoKCgpSCgoKChIKCpoKCgpSCgpSmgoKCgpSCABAwgoKCgoKCloLKgqaigpSCgoKUptaCgoKClIKUpqKCkoKCgoKClJSCgpSClAACFMKClIKCgoKClIKUgoKAgoKkgIKCyKaigpSCgoKClIKUlJQABiCClqaqyMKCgpSClIKClJSkpIKClKSkpKSClKSkprKCgoKUpsKElIKCgoKCyoKCuIKClIK2pqKCgoKClIKCgoKUpoKUgISCqIKCgoKCmpSCgpSmlIKClIKkgqaUlIKCxoKCxoKCxoKCxoKCgoL6lIKCxoKCxoKCxoKC6JSCqJSCpIL4lIKkgqSCpILGgoLGtIKmgoKCgqaylIKUtILIgrSCpJSCgoKCgqaClIKUprKCgoKCgoKCgsiCppTYgoKUlLSCpoKClIKCgoKCgriClJSCgoKUgoKClIKCgoKClJSCgpSClIKCyoKCpoKCpoKClIKCgoKmprKCgqaCgoKCpoKCpoKCgoKClIKCgoKCgpSClIKCgpSUgoKCspSUgoKUlIKCgpSCgoKC6IKClKaCpoKCgqaClIKCgqamwoKCgoKCgtqUtIKUtIKCgoKUgpTGtqaC", "379-388:1;960-964:1;969-973:1", "", "", "412:21", "1061:71,1062:9,1070:71,1071:9")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/emitterc.go", "emitterc.cs", "ACA+ooKUqKKClIKCgqiigpSUgrSCtIKCtLSClIKEgqiigpSCgpSCpIKkgqSkpIKCgqiCgoKmqKKCgpSUgpSClIKElKiCgoKoooKCgoKUgpSClAACEoKClIKUgrSCtIK0pIKUgoKUtLSCpqiCgoKClLy4goKCqIKCgoKUlISEloKKuKiixqampqampqampqampqampqampqakqKKClIKCgqaClIKUgpSCpoKCgoKCgpSCgqaCqLSEgoK4goKClIK4goKCuIKCpoKClIK4goKClIKUgriCgoKCgpSClIKUgsqClIKClIKUgoLKgoKUgriCpoKCgpSCpoKUgqaqgqqCqKKUgpSClIKUgpSoooKWgoKUgoKUhIKUgqaClIKCqLKCgpSClKaCgoKmgoKCgoKmgpSClIKUgpSmgoK4gpSCgriCgqaClJSClIKCpoKUgpSosoKClIKUpoKCgqaClIKCgoKCpoKUgpSClIKCpoKCuIKmgoK4goK4goKUgpSCqKKCgqaCgqaCpoKUlIKUgoKmgpSClKiyAAAQhIKmgoKCgoKUgpSClIKUgoKUgpSClKiygoKmgpSCgoKCgpSClIiClIKClIKUgqiygoKmgpSCpoiCiIKUhIKClKaCgpSClIKUpoKotoKCgpSUpKSkpNyigpSCgqiigpSClIKUgpSClIKCgoKosoKUgpSElJSosoKUgpSElJSogqiCgpSqgoKUqoKClLSClLqClLiClLikqKSCgqaCgpSClIKmgoSUgpSCpoKCpoKCuIKUgqiigpSCgpSClKiigpSCgpSCgrqClIKUgqaoopSmpqampKiigoKUgpSCgoK4gpSClIKUgqiiioKUlIKCpoKUgqiigpSClIKUgoKClKiCgpSogoKCgpSClIKUgoKmgpSogoKCgpSUgoKCgpSmgoKoooKUgoKCgoKmgqiCAA8olIKCgoKCgqaCgqaCgoKUgpSCtIKCxoKC2JS0goLGgoLqgoKClIKClIKUgpSCgoKCgpSClIKUgpSCqKaCgoKClIKClIKUgoKClIKCgpSClIKClIKUgpSopIKCgpSClIKUgpSCppSCyIKCpoKCpoLIgoKmgoLagoKmgoLYqKKClIKCgoKCpqKCgpSCgqaCgqaCgqaEgoKmooKCpoKUgoKCpqKClIKCpqKCgqaClIKCpqKCgqaCgpS0tIKCpoKCgoKCpoKClJSCpoKClJSCyoKCpqKCgriCgoKCgoKUpIKmgoKCgqaClpSCgqaClIKCuIKUgoKmpqSCpoKCgoKCgpSkgqaCgoKCpoKWlIKCpoKCpoKUgoKmgpSCgqaigoKmgoiUgoKUtLS0tIKClJSCpoKUtLS0tLS0tLS0tLS0tLS0goKCgoKUgpSCgoKU2IKUgoKCgpSCgqaSgpSUgpSmgpSCgqaigoKCuJSCgpSCgpSCgoKClIKClIKCuIKCpqaigpSClIKWgoKCgoKWlIKCpoKUgrimooKUgpSCqJSCgoKCgoKClIKCuIKWlIKClJSCgpSkgqaCpqaigoKCgoKWgpSClIKClJSClIKmgqaE", "", "", "910=Sprintf/1/1/1;962=yaml_emitter_check_empty_sequence/1/1/1;980=yaml_emitter_check_empty_mapping/1/1/1;1808=is_bom/1/1/1,is_break/1/1/1")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/encode.go", "encode.cs", "ACtQgoKCgoKmgoKCgoKmooKUgpSCgoKmooKCpqKmpKaCgoKClLiigoKClIKUgoKCgriCgoKClIKUgqSCgoKUgqSCpIKkgqSCgpSCgpSCpIKClLSClJS0tLS0tLS0tLS02IKSgoKCgsqCgoKCgpSClJSUpoKCgpSigoKClIKCpoKUgoKUgoKCgoKCgpKUgoLuooKCgoKUgoKCgqaigoKCgpSCgoKClIIAAhCEgpSCgpaqnoKWpMiigoKClIKUgpiCuoK6lIKUxrS0poKCgpSUpoKCpoKCpoKCgqaEgoKmgpS0tLSmgqakgoKUgoKCgoKmgqa0goKqgoKCgoKClIKCgoKCuIKUtLSCypSCgoKClIKCtoKClKKCgoKUgoKCtoKClKKCgpyCgoKCgoKClIKUgqaCgoKCtoKCgoK2goKClIKYgqaClLS0tLS0trQ=", "187-194:1;219-253:1")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/parserc.go", "parserc.cs", "AB+IAaKCgoKUrKKCgoKElIKUlIKClJSCgpSUgrqCgoKCqKSWgqiogoKCgqaCgoKCgoKoppSmpqampqampqampqampqampqampqampgAFEKKCgpSClILcggACEqSCgqiCgoKCgsqKgpSClIKIgoKCgoKCgoKC3AAGEISCgoKClIKClIKUlIKClAAHEJiCyqauooKCpoqCgqYAAhCigoKmgpSCgoKCppSC3IKCgpSmgoKCgoKCgoIAAjymgoKmgoKC3IKCpoKUgoKCgoKCgoKCgpSCgoKCgoKCgoKmgoKCgoKCgoKCgpSCgoKCgoLKgoKCgpSCgoKCpoKmyoKCgoIACBKUgoKCgoKClIKUAAoWgoKUhIKCAAgSgpSCgoIACBKClIKCggAIEoKClJSCgoIACBKCgpSUgoKUAAkUpoKClJSuooKCgpSCpoKCpoKCgoKCgoKUgoKUgqaCgoKU3IKmgoIABBKigoKmgoKCgoKCgpSIgpSClIKUygACEqKCpoKCpoKCmAADHKKCgoKUgqaCgqqC3IKmgoKCgoKUhoKUgpSCgoKCyoKCpoKCAAQcooKClIKCgoKClIaClIKUggACHqKCgoKUgpSCgpSCgoKCgoKmgoLcgoLugoKCgriCgpTKlIKuooKClIaClIKCgq6igoKUgoKCgpSCgqaCrqKCgpSCygACHqKCgoKmgoKmgoKCgoKCpoKC3IKCgoKUhoKUgpSCgriCgoLKgoKuooKClIKClIKCgoKUgoKmgqiCAAcQpty4gpSCgqaCgoKUlIKUlLiCuIKUpoKCgriCgriClIKUqIKCgoKUvLiCgoI=")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/readerc.go", "readerc.cs", "AB88goKCgoIABhikgoK6goKCgoKCgoKCgoKCgoKUlKiiloKogqiClIKWgoKCgoKUrqKCAAIQAAIUgqiCgrqCgoKCgoKCqJaChoKCgqaWgoKClJYAASqClLS0tLbMgoK4qJS0tLS0uIKWgsyoAA0MzILsgoKUAAI4goK4qJiCzIKWgoK4qJiCzJTIvgAZFMyCloSCgoSCgoKEgoKCloKCgoKmyIKCgoIAAhCCgpSC")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/resolve.go", "resolve.cs", "ACNAgvSCgoKCgpSClJQACh6CgoIADySClIKCgoLcgoKClJSmgoKClJSmgpSkppSCgoKmgqSkgpSCgqSCgtiqgoKUhIKuzIKCzoKCgriCgoKClKaCgpSCgoKmgoKCgpSmgoKUgoKCgpQAAxCCgoKClKaCgpSCgoKClOrGqoKCgoKCgoKCgoKCgpSCgoKmqgAGGIqCgoKmgpSCgqY=", "132-151:1", "", "57=NaN/1/1/8,Inf/1/3/9,Inf/2/3/10,Inf/3/3/11", "", "137:43,138:9")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/scannerc.go", "scannerc.cs", "ACH2B6SogoKUgoKCtoKCgoKCgoKCgoKCgoKSuoKClIKClIKUgoKClIKUgoKCqIKCgpaCgoK2graCtoK0pIKCgoKCqKSWgqiCgrqCgoKUgpSogoKCgoKCpoKCgpSmooKCgpC6pIqGgoKCgoKCqIK4gqikgqiCppaCAAIQgqqCqIKogqaCloKogqaChJSSgpSGlIKCuoKogqiCuoK6gqiCqIKogqiCqIKogqiCqIKogqiCAAIuAAAcqMqCggACFoSCuIKUqoqagu6ClIKUqIKChIK6gpTOhAAGEIKC2KiCgoKCgpQABBKEgqaGgoKC7MqClJSspIKmgpaMgoKUiJSGrKjKloKUqIaWlJaWltyCqKaCgqiCqIKmlsqCqKSCqIKmloKCloKopIKogqaWlIKClJbMgqiGgqiCqJaCgpbMgqiEgqiCqJiCgpbMgqiEgqiWgoKWyoKohISCqIIABBKCqJaCgpbKgqiGhIKogrqCqJaCgpbKgqikloKEhsqWpqiClpyGgrqCuqiCgpbKgqikgqiWgoKUgqikgqiWgoKUgqikgqiWgoKUgqikgqiWgoKUgqikgqiWgoKUgqikloSClIIAAhCCpoKCggADFoKCgoKIgoKCzIKCuoKClJaCprgAAhakgpaCgqiEgoKUlgAGEoSSgpSWAAcUlKiCpoKCgriKgoKCzIKUqIKClKYAAhakgqaCgoKCuoKUqIKUlIIAAhKkgpSCgoK6gqiCuJaClAAEGqaClIKEgoKmgoKCuoKmggACEqKmgqaCgoK6gqiClIKUqIKCgrqCqIKUgpSmgoKmopaCloKmgoKCuAABEoyCgpSUqO6uoqSWgqaIgpaCqIKUppqCqISCqIKomILMgpSClKaW7qikgpSClKaWloKUgoKCuoKYgpS4gqikgpqCqIIAAhIAABiCgqaUgpSmgpSUgqimgoSCpoa6loKCgrqCzIKCgoKUqKSCloKogoSClJSWgpSEgpSogpaGgpSUgpSClIKClJS6gpSCgoKmgoKUgoKCzIKUqIKClKaWgoKClLqSgqiClIKIloSCppSWgpaWgoKCuoKmloK6gpSCqO6ClKqiloKEgpSCgoKmgqiCuoKogpaCqIKCgpSCpqikgpaChIKmAAAQlKiClKiCgoSCgoSEgoSEhIKUgoKChISWlLS0tLS0tLS0tLS0tLSCtIK0goK0goK0tLS0lKaCloKWgpSCgpSUqIKUlIKCgoKCgoKClIKCgqiCupSCuIKogoKmgrqChIKUpoKogoKClKaCuoSCgpSmgpSClIK6gpbugpSopIKClIKWhIKUAAAQqIKohoyogoSCgpSmgpSCgpSCupSCgrqCqIKmgoaClKiClKaCqIKCgpSmgrqCugAHEoKUpqKCpoKUgoKUgpSCgoKClIKClIKUgoKClJS4lILcpqKUgqaCgoKCpoKUgpScgoKCgriCgoKUgoKUgoKEgoyChJTugoKmgriClIKCgoKmhu6CgqaCpoKUppaCgoKUgoKUgpSCgpS4goKCgoK4ggAHEA==", "652-652:1;748-761:1", "", "335=is_blank/1/1/10,is_blankz/2/2/13;407=Sprintf/1/1/2;437=Sprintf/1/1/2;1169=is_blankz/1/1/1;1345=is_hex/1/2/1,is_hex/2/2/2;1598=is_blankz/1/1/7;1863=is_blankz/1/1/7", "", "260:64,261:9")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/sorter.go", "sorter.cs", "ABsygoKCgoKCgoKClIKClIKCgoKUgpSUgpSCgoKCgpSCgoKUgoKUpoKCgoKCgoK4gpSClIKUgpSUqoKUpKSkgpSkqoKUpKSkpA==")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/writerc.go", "writerc.cs", "AB00goKCqKKCqIKmgpSC")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/yaml.go", "yaml.cs", "ACysAYIABxqCzoIAAhCygoKCgoKUgoKUgoKUrqKCgoKClIKClKaigoKCkoKCgoKUlIKUAAJaooKCkoKCggAFFoIABBiygpKusoKCkoKCgoKSgoKogoKUqIKogqqygoKmooKClKbcgqaiAAYWggAixAGCroKsgoKUgpSkpILGgqaCxpSmgq6CgoKClIKUggATSsiCgqaCgoKCgqaCgoKCgoKCgqaUgoKUgqaCgoKClLS0tLamgpSClIKUtIKClIKUgpSCgpSClKKCgpSClJSCgtikpoKUpoKCpoKCpu6CgoIABhaCgoKClJSUpKSkpKSkpKSCgoKUgqak", "", "", "55=newParserFromReader/1/1/1;141=newEncoderWithWriter/1/1/1;308=shortTag/1/1/1", "70:17,90:17,105:17,127:17,150:17,160:17,194:17")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/yamlh.go", "yamlh.cs", "AHnMAoKUpKSkpKSkpKSkpKSkpKSkpKSkpKSkpAAcagAOHoKClAAUXoKCAGm4AoKUpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSk")]
[assembly: GoPositionMap("go.yaml.in/yaml/v3@v3.0.5/yamlprivateh.go", "yamlprivateh.cs", "ACVggqiCqIKogqiCgoKUgpSogqiCAAIYgqiCqIKogqiEqIKugqiEAAIYhAACGoQAAhqGgpSClIKUgpQ=")]
// </GoSourcePositionMaps>

namespace go.go.yaml.@in.yaml.v3;

using static global::go.go.yaml.@in.yaml.v3.yaml_package;
using reflect = global::go.reflect_package;

[GoPackage("yaml", ImportPath = "go.yaml.in/yaml/v3")]
public static partial class yaml_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface obsoleteUnmarshaler {}
    internal partial struct decoder {}
    [GoBoxViews] internal partial struct encoder {}
    internal partial struct init_type {}
    internal partial struct keyList {}
    [GoBoxViews] internal partial struct parser {}
    internal partial struct resolveMapItem {}
    internal partial struct structInfo {}
    internal partial struct yamlError {}
    internal partial struct yaml_alias_data_t {}
    internal partial struct yaml_break_t {}
    internal partial struct yaml_comment_t {}
    internal partial struct yaml_document_t {}
    internal partial struct yaml_emitter_state_t {}
    internal partial struct yaml_emitter_t {}
    internal partial struct yaml_emitter_t_anchor_data {}
    internal partial struct yaml_emitter_t_anchors {}
    internal partial struct yaml_emitter_t_scalar_data {}
    internal partial struct yaml_emitter_t_tag_data {}
    internal partial struct yaml_encoding_t {}
    internal partial struct yaml_error_type_t {}
    internal partial struct yaml_event_t {}
    internal partial struct yaml_event_type_t {}
    internal partial struct yaml_mapping_style_t {}
    internal partial struct yaml_mark_t {}
    internal partial struct yaml_node_item_t {}
    internal partial struct yaml_node_pair_t {}
    internal partial struct yaml_node_t {}
    internal partial struct yaml_node_t_mapping {}
    internal partial struct yaml_node_t_scalar {}
    internal partial struct yaml_node_t_sequence {}
    internal partial struct yaml_node_type_t {}
    internal partial struct yaml_parser_state_t {}
    internal partial struct yaml_parser_t {}
    internal partial struct yaml_scalar_style_t {}
    internal partial struct yaml_sequence_style_t {}
    internal partial struct yaml_simple_key_t {}
    internal partial struct yaml_style_t {}
    internal partial struct yaml_tag_directive_t {}
    internal partial struct yaml_token_t {}
    internal partial struct yaml_token_type_t {}
    internal partial struct yaml_version_directive_t {}
    public partial interface IsZeroer {}
    public partial interface Marshaler {}
    public partial interface Unmarshaler {}
    public partial struct Decoder {}
    public partial struct Encoder {}
    public partial struct Kind {}
    public partial struct Node {}
    public partial struct Style {}
    public partial struct TypeError {}
    public partial struct fieldInfo {}
    // </TypeAccessibility>

    // This package initializes from ᴛᴛinit (package_init.cs). A program's entry point runs
    // it before main; with no Go main to do that (a library used from C#, a test host), this runs it.

    // <PackageInitializers>
    [GoInit] internal static void initᴛᴛpackage() => builtin.initLibrary(ᴛᴛinit);
    // </PackageInitializers>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(global::go.encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(global::go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(yaml_package.Decoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛDecoder;
[GoMethodHost(typeof(yaml_package.Encoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛEncoder;
[GoMethodHost(typeof(yaml_package.Node)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛNode;
[GoMethodHost(typeof(yaml_package.TypeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛTypeError;
[GoMethodHost(typeof(yaml_package.decoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛdecoder;
[GoMethodHost(typeof(yaml_package.encoder)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛencoder;
[GoMethodHost(typeof(yaml_package.keyList)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛkeyList;
[GoMethodHost(typeof(yaml_package.parser)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛparser;
[GoMethodHost(typeof(yaml_package.yaml_event_t)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛyaml_event_t;
[GoMethodHost(typeof(yaml_package.yaml_event_type_t)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛyaml_event_type_t;
[GoMethodHost(typeof(yaml_package.yaml_parser_state_t)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛyaml_parser_state_t;
[GoMethodHost(typeof(yaml_package.yaml_token_type_t)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class yamlᴛyaml_token_type_t;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class yamlᴛDecoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void KnownFields(this ref Decoder dec, bool enable) => yaml_package.KnownFields⁔(ref dec, enable);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Decode(this ж<Decoder> Ꮡdec, any v) => yaml_package.Decode⁔(Ꮡdec, v);
}
partial class yamlᴛEncoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Encode(this ж<Encoder> Ꮡe, any v) => yaml_package.Encode⁔(Ꮡe, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIndent(this ref Encoder e, nint spaces) => yaml_package.SetIndent⁔(ref e, spaces);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CompactSeqIndent(this ref Encoder e) => yaml_package.CompactSeqIndent⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void DefaultSeqIndent(this ref Encoder e) => yaml_package.DefaultSeqIndent⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Close(this ж<Encoder> Ꮡe) => yaml_package.Close⁔(Ꮡe);
}
partial class yamlᴛNode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Decode(this ж<Node> Ꮡn, any v) => yaml_package.Decode⁔(Ꮡn, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Encode(this ж<Node> Ꮡn, any v) => yaml_package.Encode⁔(Ꮡn, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsZero(this ref Node n) => yaml_package.IsZero⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string LongTag(this ref Node n) => yaml_package.LongTag⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ShortTag(this ref Node n) => yaml_package.ShortTag⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool indicatedString(this ref Node n) => yaml_package.indicatedString⁔(ref n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetString(this ref Node n, @string s) => yaml_package.SetString⁔(ref n, s);
}
partial class yamlᴛTypeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref TypeError e) => yaml_package.Error⁔(ref e);
}
partial class yamlᴛdecoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void terror(this ref decoder d, ж<Node> Ꮡn, @string tag, reflect.Value @out) => yaml_package.terror⁔(ref d, Ꮡn, tag, @out);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static bool /*good*/ callUnmarshaler(this ref decoder d, ж<Node> Ꮡn, Unmarshaler u) => yaml_package.callUnmarshaler⁔(ref d, Ꮡn, u);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ callObsoleteUnmarshaler(this ж<decoder> Ꮡd, ж<Node> Ꮡn, obsoleteUnmarshaler u) => yaml_package.callObsoleteUnmarshaler⁔(Ꮡd, Ꮡn, u);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (reflect.Value newout, bool unmarshaled, bool good) prepare(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.prepare⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value /*field*/ fieldByIndex(this ref decoder d, ж<Node> Ꮡn, reflect.Value v, slice<nint> index) => yaml_package.fieldByIndex⁔(ref d, Ꮡn, v, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ unmarshal(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.unmarshal⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ document(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.document⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ alias(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.alias⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool @null(this ref decoder d, reflect.Value @out) => yaml_package.null⁔(ref d, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool scalar(this ref decoder d, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.scalar⁔(ref d, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ sequence(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.sequence⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ mapping(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.mapping⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*good*/ mappingStruct(this ж<decoder> Ꮡd, ж<Node> Ꮡn, reflect.Value @out) => yaml_package.mappingStruct⁔(Ꮡd, Ꮡn, @out);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setPossiblyUnhashableKey(this ref decoder d, map<any, bool> m, any key, bool value) => yaml_package.setPossiblyUnhashableKey⁔(ref d, m, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool getPossiblyUnhashableKey(this ref decoder d, map<any, bool> m, any key) => yaml_package.getPossiblyUnhashableKey⁔(ref d, m, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void merge(this ж<decoder> Ꮡd, ж<Node> Ꮡparent, ж<Node> Ꮡmerge, reflect.Value @out) => yaml_package.merge⁔(Ꮡd, Ꮡparent, Ꮡmerge, @out);
}
partial class yamlᴛencoder {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ж<encoder> Ꮡe) => yaml_package.init⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ж<encoder> Ꮡe) => yaml_package.finish⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void destroy(this ж<encoder> Ꮡe) => yaml_package.destroy⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void emit(this ж<encoder> Ꮡe) => yaml_package.emit⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void must(this ref encoder e, bool ok) => yaml_package.must⁔(ref e, ok);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void marshalDoc(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.marshalDoc⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void marshal(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.marshal⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void mapv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.mapv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value /*field*/ fieldByIndex(this ref encoder e, reflect.Value v, slice<nint> index) => yaml_package.fieldByIndex⁔(ref e, v, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void structv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.structv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void mappingv(this ж<encoder> Ꮡe, @string tag, Action f) => yaml_package.mappingv⁔(Ꮡe, tag, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void slicev(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.slicev⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void stringv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.stringv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void boolv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.boolv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void intv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.intv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void uintv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.uintv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void timev(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.timev⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void floatv(this ж<encoder> Ꮡe, @string tag, reflect.Value @in) => yaml_package.floatv⁔(Ꮡe, tag, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void nilv(this ж<encoder> Ꮡe) => yaml_package.nilv⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void emitScalar(this ж<encoder> Ꮡe, @string value, @string anchor, @string tag, yaml_scalar_style_t style, slice<byte> head, slice<byte> line, slice<byte> foot, slice<byte> tail) => yaml_package.emitScalar⁔(Ꮡe, value, anchor, tag, style, head, line, foot, tail);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void nodev(this ж<encoder> Ꮡe, reflect.Value @in) => yaml_package.nodev⁔(Ꮡe, @in);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void node(this ж<encoder> Ꮡe, ж<Node> Ꮡnode, @string tail) => yaml_package.node⁔(Ꮡe, Ꮡnode, tail);
}
partial class yamlᴛkeyList {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint Len(this keyList l) => yaml_package.Len⁔(l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Swap(this keyList l, nint i, nint j) => yaml_package.Swap⁔(l, i, j);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool Less(this keyList l, nint i, nint j) => yaml_package.Less⁔(l, i, j);
}
partial class yamlᴛparser {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ж<parser> Ꮡp) => yaml_package.init⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void destroy(this ж<parser> Ꮡp) => yaml_package.destroy⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void expect(this ж<parser> Ꮡp, yaml_event_type_t e) => yaml_package.expect⁔(Ꮡp, e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static yaml_event_type_t peek(this ж<parser> Ꮡp) => yaml_package.peek⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void fail(this ref parser p) => yaml_package.fail⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void anchor(this ref parser p, ж<Node> Ꮡn, slice<byte> anchor) => yaml_package.anchor⁔(ref p, Ꮡn, anchor);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> parse(this ж<parser> Ꮡp) => yaml_package.parse⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> node(this ref parser p, Kind kind, @string defaultTag, @string tag, @string value) => yaml_package.node⁔(ref p, kind, defaultTag, tag, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> parseChild(this ж<parser> Ꮡp, ж<Node> Ꮡparent) => yaml_package.parseChild⁔(Ꮡp, Ꮡparent);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> document(this ж<parser> Ꮡp) => yaml_package.document⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> alias(this ж<parser> Ꮡp) => yaml_package.alias⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> scalar(this ж<parser> Ꮡp) => yaml_package.scalar⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> sequence(this ж<parser> Ꮡp) => yaml_package.sequence⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Node> mapping(this ж<parser> Ꮡp) => yaml_package.mapping⁔(Ꮡp);
}
partial class yamlᴛyaml_event_t {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static yaml_scalar_style_t scalar_style(this ref yaml_event_t e) => yaml_package.scalar_style⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static yaml_sequence_style_t sequence_style(this ref yaml_event_t e) => yaml_package.sequence_style⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static yaml_mapping_style_t mapping_style(this ref yaml_event_t e) => yaml_package.mapping_style⁔(ref e);
}
partial class yamlᴛyaml_event_type_t {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this yaml_event_type_t e) => yaml_package.String⁔(e);
}
partial class yamlᴛyaml_parser_state_t {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this yaml_parser_state_t ps) => yaml_package.String⁔(ps);
}
partial class yamlᴛyaml_token_type_t {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this yaml_token_type_t tt) => yaml_package.String⁔(tt);
}
// </MethodForwarders>
