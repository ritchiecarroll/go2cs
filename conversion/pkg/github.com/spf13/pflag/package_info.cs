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
using encoding = go.encoding_package;
using goflag = go.flag_package;
using io = go.io_package;
using net = go.net_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.spf13.pflag_package;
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
[assembly: GoTypeAlias("ParseErrorsWhitelist", "go.github.com.spf13.pflag_package.ParseErrorsAllowlist")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<InvalidSyntaxError, error>(Pointer = true)]
[assembly: GoImplement<InvalidValueError, error>(Pointer = true)]
[assembly: GoImplement<NotExistError, error>(Pointer = true)]
[assembly: GoImplement<ValueRequiredError, error>(Pointer = true)]
[assembly: GoImplement<boolSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<boolValue, Value>(Pointer = true)]
[assembly: GoImplement<boolfuncValue, Value>]
[assembly: GoImplement<bytesBase64Value, Value>(Pointer = true)]
[assembly: GoImplement<bytesHexValue, Value>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<countValue, Value>(Pointer = true)]
[assembly: GoImplement<durationSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<durationValue, Value>(Pointer = true)]
[assembly: GoImplement<flagValueWrapper, Value>(Pointer = true)]
[assembly: GoImplement<float32SliceValue, Value>(Pointer = true)]
[assembly: GoImplement<float32Value, Value>(Pointer = true)]
[assembly: GoImplement<float64SliceValue, Value>(Pointer = true)]
[assembly: GoImplement<float64Value, Value>(Pointer = true)]
[assembly: GoImplement<funcValue, Value>]
[assembly: GoImplement<int16Value, Value>(Pointer = true)]
[assembly: GoImplement<int32SliceValue, Value>(Pointer = true)]
[assembly: GoImplement<int32Value, Value>(Pointer = true)]
[assembly: GoImplement<int64SliceValue, Value>(Pointer = true)]
[assembly: GoImplement<int64Value, Value>(Pointer = true)]
[assembly: GoImplement<int8Value, Value>(Pointer = true)]
[assembly: GoImplement<intSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<intValue, Value>(Pointer = true)]
[assembly: GoImplement<ipMaskValue, Value>(Pointer = true)]
[assembly: GoImplement<ipNetSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<ipNetValue, Value>(Pointer = true)]
[assembly: GoImplement<ipSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<ipValue, Value>(Pointer = true)]
[assembly: GoImplement<stringArrayValue, Value>(Pointer = true)]
[assembly: GoImplement<stringSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<stringToInt64Value, Value>(Pointer = true)]
[assembly: GoImplement<stringToIntValue, Value>(Pointer = true)]
[assembly: GoImplement<stringToStringValue, Value>(Pointer = true)]
[assembly: GoImplement<stringValue, Value>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<textValue, Value>]
[assembly: GoImplement<timeValue, Value>(Pointer = true)]
[assembly: GoImplement<uint16Value, Value>(Pointer = true)]
[assembly: GoImplement<uint32Value, Value>(Pointer = true)]
[assembly: GoImplement<uint64Value, Value>(Pointer = true)]
[assembly: GoImplement<uint8Value, Value>(Pointer = true)]
[assembly: GoImplement<uintSliceValue, Value>(Pointer = true)]
[assembly: GoImplement<uintValue, Value>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Flag))]
[assembly: GoFieldAccess(typeof(FlagSet))]
[assembly: GoFieldAccess(typeof(boolSliceValue))]
[assembly: GoFieldAccess(typeof(durationSliceValue))]
[assembly: GoFieldAccess(typeof(flagValueWrapper))]
[assembly: GoFieldAccess(typeof(float32SliceValue))]
[assembly: GoFieldAccess(typeof(float64SliceValue))]
[assembly: GoFieldAccess(typeof(int32SliceValue))]
[assembly: GoFieldAccess(typeof(int64SliceValue))]
[assembly: GoFieldAccess(typeof(intSliceValue))]
[assembly: GoFieldAccess(typeof(ipNetSliceValue))]
[assembly: GoFieldAccess(typeof(ipSliceValue))]
[assembly: GoFieldAccess(typeof(stringArrayValue))]
[assembly: GoFieldAccess(typeof(stringSliceValue))]
[assembly: GoFieldAccess(typeof(stringToInt64Value))]
[assembly: GoFieldAccess(typeof(stringToIntValue))]
[assembly: GoFieldAccess(typeof(stringToStringValue))]
[assembly: GoFieldAccess(typeof(timeValue))]
[assembly: GoFieldAccess(typeof(uintSliceValue))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/bool.go", "bool.cs", "ABEeooKmgoKCpoKmlJSCuIKCgpSqgqiCgqqCqIKSqoKogoKCqoKogoI=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/bool_func.go", "bool_func.cs", "AAkMlJSUnIKogoKCroKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/bool_slice.go", "bool_slice.cs", "ABAegoKCgqqGloKCqIKCgoKUpoKUppSogqiEgoKmlKaCpoKmgoKClIKmgoKCgoKCpoKmgoKClKaChIKUgoKCgoKCpqiCgoKUqoKogqqCuIK6goKCqIKCgqqCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/bytes.go", "bytes.cs", "AA8cgqiClIKmlKiCpqKCpoSUgqaogpSCpqqCqIKqgriCuoKCgqiCgoKqgqiCzoKogqSCppSogqaigqaEgoKmqIKUgqaqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/count.go", "count.cs", "AAsQooKmhIKClIKCpoKmlIKCgpSogoKClKyCqIKCqIKogqyCgoKogoKCrIKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/duration.go", "duration.cs", "AAsUooKmgoKCpoKmlIK4goKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/duration_slice.go", "duration_slice.cs", "ABAegoKCgqaCgoKCgoKCqIKUlIKmgqaCgoKUpoKmgqaCgoKUgqaCgoKCgoKmgqaCgoKUpoKEgpSCgoKCgoKoqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/errors.go", "errors.cs", "ABc4gpSmpqamgqaqgqyCAAgYgoKCpqiCqoKsggAIGIKCgoKUlKiCqIKoggAGFIKqgg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/flag.go", "flag.cs", "ABj8AQA+ygGCgoKCgpSCgoKUAAIQooKCgoKClIKCgoKCzoKClKaigqqCgpSogqqCrIKCpoKCgpSUpoK6gqqCgoKmrIKsgoKmgoKClJSmgr6CqKKsgoKUgoKClIKogqiCgoKCpoKCpoKCgpSsgqyCgoKUgpSCgqyCgoKUgpSCqoKCgpSCqoKqgqiigoKCpoKC7oKClIKUpoKUrKKCgoKUgpSCqoKEgpSogqqCgqqClKYADQSkxMSkpKSkpKQABBLEgoKCgoKCgqa4gpS0tLS0tLS0tLaugoKmgoKUgoKUrIKCqpSYgoKCloKsgpiCloKUgqaugpSUgoKCpoKClKaCgpSCpLSCxoLG3IKCpoKCgpSmgqamgoKEpqqCqIKoooIAAhaCgriWmIKClKqCqJaWlgABEIKohO6CqIKospSCgoKClIKmgoKUgpSCgoKUgpSCgoKCgpSqooKUgoIABBaCqIKqooKUqqKCgoKUvoKEpoKEqIKUpsKCgoKCpoKCpIKUgqSogqakgtiChIKEgoSClrimgoKUptKUgqaClIKClIKCpKiCgqaCpMrYgoSCgoSChIKChIKWyqaCpoKClKaygpaCgoK4prKCgoKCgoKClIKmgoKCgpSUlIKmrqKCgqaUlIKmmIKClKSClIK0xgAEFKKClIKClKSClIK0xqiCqoSshKiCqIKomILuqIKsgoKC", "271-271:1;711-764:1;913-917:1;1178-1180:1", "", "661=String/1/1/5")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/float32.go", "float32.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/float32_slice.go", "float32_slice.cs", "ABAegoKCgqaCgoKCgoKCgpSWgpSUgqaCpoKCgpSmgoKClKaCpoKCgpSCpoKCgoKCgqaCpoKCgpSmgoSClIKCgoKCgoKUlqiCgoKUqoKogqqCuIK6goKCqIKCgqqCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/float64.go", "float64.cs", "AAsQooKmgoKCpoKmlIK4goKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/float64_slice.go", "float64_slice.cs", "ABAegoKCgqaCgoKCgoKCqIKUlIKmgqaCgoKUpoKmgqaCgoKUgqaCgoKCgoKmgqaCgoKUpoKEgpSCgoKCgoKoqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/func.go", "func.cs", "AAkMlJScgqiCgq6CqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/golangflag.go", "golangflag.cs", "ABEegqaCAA0mhIKmuIKCpoKmgqaCpoKupAAHEoKUgpSoooKUgqiygpSClIKUroKCgoKmlLS0tLS0tMQABRCCgoKCpg==", "108-110:1;122-146:1", "", "70=wrapFlagValue/1/1/3,String/1/1/6")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int.go", "int.cs", "AAsQooKmgoKCpoKmlIK4goKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int16.go", "int16.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int32.go", "int32.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int32_slice.go", "int32_slice.cs", "ABAegoKCgqaCgoKCgoKCgpSWgpSUgqaCpoKCgpSmgoKClKaCpoKCgpSCpoKCgoKCgqaCpoKCgpSmgoSClIKCgoKCgoKUlqiCgoKUqoKogqqCuIK6goKCqIKCgqqCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int64.go", "int64.cs", "AAsQooKmgoKCpoKmlIK4goKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int64_slice.go", "int64_slice.cs", "ABAegoKCgqaCgoKCgoKCqIKUlIKmgqaCgoKUpoKmgqaCgoKUgqaCgoKCgoKmgqaCgoKUpoKEgpSCgoKCgoKoqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int8.go", "int8.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/int_slice.go", "int_slice.cs", "ABAegoKCgqaCgoKCgoKCqIKUlIKmgqaCgoKUpoKCgpSCpoKCgoKCgqaCpoKCgpSmgoSClIKCgoKCgqiogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/ip.go", "ip.cs", "AA0YooKmgoKClIKClIKmgqaCgoKUqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/ip_slice.go", "ip_slice.cs", "ABEggoKCgqqGloKCqIKCgoKUpoKUppSogqiEgoKmlKaCpoKmgoKClIKmgoKCgoKCpoKmgoKClKaChIKUgoKCgoKUlKiCgoKUqoKogqqCuIK6goKCqIKCgqqCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/ipmask.go", "ipmask.cs", "AA0YooKmgoKCgpSCpoKqooKCgpiCgoKCgpSUgoKCpqaCgoKUqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/ipnet.go", "ipnet.cs", "AA0YgoKmgoKClIKmgqaigqaCgoKUqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/ipnet_slice.go", "ipnet_slice.cs", "ABEggoKCgqqGloKCqIKCgoKUpoKUppSogqiEguK2gqaChIKUgoKCgoKUlKiCgoKUqoKogqqCuIK6goKCqIKCgqqCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/string.go", "string.cs", "AAkMooKmgoKUgqaUgqiCgoKUqoKogqqCuIK6goKCqIKCgqqCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/string_array.go", "string_array.cs", "AAwSgoKCgqaCgoKUlKaCgqaCgoKUgqaCgoKUpoKmgoKmgoSClLiCgoKUrIKogqyCuIK8goKCqIKCgqyCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/string_slice.go", "string_slice.cs", "ABIegoKCgqaCgpSCgqaCgoKCgpSCpoKCgpSClJSCpoKmgoKmgoKmgoKmgqaChIKUuIKCgpQAAhSCqIIAAhSCuIIAAxSCgoKogoKCAAIUgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/string_to_int.go", "string_to_int.cs", "ABEggoKCgqiCgoKCgoKUgpKCpoKUgqaCpoKmgoKCgoKUgoKClKaChIKUgoKCgoKUgpKCpqiCgoKUrIKogqyCuIK8goKCqIKCgqyCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/string_to_int64.go", "string_to_int64.cs", "ABEggoKCgqiCgoKCgoKUgpKCpoKUgqaCpoKmgoKCgoKUgoKClKaChIKUgoKCgoKUgpKCpqiCgoKUrIKogqyCuIK8goKCqIKCgqyCqII=")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/string_to_string.go", "string_to_string.cs", "ABQigoKCgqiigoKUpLSCgoKCyIKCgoKUlIKUgqaCpoKmsoKClJSCgoKmgoKClIKmgoSClIKCgpSCgoKClJSogoKClKyCqIKsgriCvIKCgqiCgoKsgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/text.go", "text.cs", "AA8YgoKClIKClIKUgqaCpoKmgoKCpqqCqIKCgpSClKiCqIKogriC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/time.go", "time.cs", "ABAeooLegoKCgoKUgqaCgoKUpqiCpoKClLqCgoKCpoKCpoKCpqqCqIKqgqiCuoKogoKCqoKogg==")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/uint.go", "uint.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/uint16.go", "uint16.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/uint32.go", "uint32.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/uint64.go", "uint64.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/uint8.go", "uint8.cs", "AAsQooKmgoKCpoKmlIKCgpSogoKClKqCqIKqgriCuoKCgqiCgoKqgqiC")]
[assembly: GoPositionMap("github.com/spf13/pflag@v1.0.9/uint_slice.go", "uint_slice.cs", "ABAegoKCgqaCgoKCgoKUlIKUlIKmgqaCgoKUpoKCgpSmgqaCgoKUgqaCgoKCgoKmgqaCgoKUpoKEgpSCgoKCgpSUqIKCgpSqgqiCqoK4grqCgoKogoKCqoKogg==")]
// </GoSourcePositionMaps>

namespace go.github.com.spf13;

using static go.github.com.spf13.pflag_package;
using encoding = go.encoding_package;
using goflag = go.flag_package;
using io = go.io_package;
using net = go.net_package;
using time = go.time_package;

[GoPackage("pflag", ImportPath = "github.com/spf13/pflag")]
public static partial class pflag_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface boolFlag {}
    internal partial interface goBoolFlag {}
    internal partial struct boolSliceValue {}
    internal partial struct boolValue {}
    internal partial struct bytesBase64Value {}
    internal partial struct bytesHexValue {}
    internal partial struct countValue {}
    internal partial struct durationSliceValue {}
    internal partial struct durationValue {}
    internal partial struct flagValueWrapper {}
    internal partial struct float32SliceValue {}
    internal partial struct float32Value {}
    internal partial struct float64SliceValue {}
    internal partial struct float64Value {}
    internal partial struct int16Value {}
    internal partial struct int32SliceValue {}
    internal partial struct int32Value {}
    internal partial struct int64SliceValue {}
    internal partial struct int64Value {}
    internal partial struct int8Value {}
    internal partial struct intSliceValue {}
    internal partial struct intValue {}
    internal partial struct ipMaskValue {}
    internal partial struct ipNetSliceValue {}
    internal partial struct ipNetValue {}
    internal partial struct ipSliceValue {}
    internal partial struct ipValue {}
    internal partial struct notExistErrorMessageType {}
    internal partial struct stringArrayValue {}
    internal partial struct stringSliceValue {}
    internal partial struct stringToInt64Value {}
    internal partial struct stringToIntValue {}
    internal partial struct stringToStringValue {}
    internal partial struct stringValue {}
    internal partial struct textValue {}
    internal partial struct timeValue {}
    internal partial struct uint16Value {}
    internal partial struct uint32Value {}
    internal partial struct uint64Value {}
    internal partial struct uint8Value {}
    internal partial struct uintSliceValue {}
    internal partial struct uintValue {}
    public partial interface SliceValue {}
    public partial interface Value {}
    public partial struct ErrorHandling {}
    public partial struct Flag {}
    public partial struct FlagSet {}
    public partial struct InvalidSyntaxError {}
    public partial struct InvalidValueError {}
    public partial struct NormalizedName {}
    public partial struct NotExistError {}
    public partial struct ParseErrorsAllowlist {}
    public partial struct ValueRequiredError {}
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbase64() => builtin.initPackage(typeof(go.encoding.base64_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸcsv() => builtin.initPackage(typeof(go.encoding.csv_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(go.encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(pflag_package.Flag)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛFlag;
[GoMethodHost(typeof(pflag_package.FlagSet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛFlagSet;
[GoMethodHost(typeof(pflag_package.InvalidSyntaxError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛInvalidSyntaxError;
[GoMethodHost(typeof(pflag_package.InvalidValueError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛInvalidValueError;
[GoMethodHost(typeof(pflag_package.NotExistError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛNotExistError;
[GoMethodHost(typeof(pflag_package.ValueRequiredError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛValueRequiredError;
[GoMethodHost(typeof(pflag_package.boolSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛboolSliceValue;
[GoMethodHost(typeof(pflag_package.boolValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛboolValue;
[GoMethodHost(typeof(pflag_package.boolfuncValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛboolfuncValue;
[GoMethodHost(typeof(pflag_package.bytesBase64Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛbytesBase64Value;
[GoMethodHost(typeof(pflag_package.bytesHexValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛbytesHexValue;
[GoMethodHost(typeof(pflag_package.countValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛcountValue;
[GoMethodHost(typeof(pflag_package.durationSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛdurationSliceValue;
[GoMethodHost(typeof(pflag_package.durationValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛdurationValue;
[GoMethodHost(typeof(pflag_package.flagValueWrapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛflagValueWrapper;
[GoMethodHost(typeof(pflag_package.float32SliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛfloat32SliceValue;
[GoMethodHost(typeof(pflag_package.float32Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛfloat32Value;
[GoMethodHost(typeof(pflag_package.float64SliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛfloat64SliceValue;
[GoMethodHost(typeof(pflag_package.float64Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛfloat64Value;
[GoMethodHost(typeof(pflag_package.funcValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛfuncValue;
[GoMethodHost(typeof(pflag_package.int16Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛint16Value;
[GoMethodHost(typeof(pflag_package.int32SliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛint32SliceValue;
[GoMethodHost(typeof(pflag_package.int32Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛint32Value;
[GoMethodHost(typeof(pflag_package.int64SliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛint64SliceValue;
[GoMethodHost(typeof(pflag_package.int64Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛint64Value;
[GoMethodHost(typeof(pflag_package.int8Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛint8Value;
[GoMethodHost(typeof(pflag_package.intSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛintSliceValue;
[GoMethodHost(typeof(pflag_package.intValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛintValue;
[GoMethodHost(typeof(pflag_package.ipMaskValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛipMaskValue;
[GoMethodHost(typeof(pflag_package.ipNetSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛipNetSliceValue;
[GoMethodHost(typeof(pflag_package.ipNetValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛipNetValue;
[GoMethodHost(typeof(pflag_package.ipSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛipSliceValue;
[GoMethodHost(typeof(pflag_package.ipValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛipValue;
[GoMethodHost(typeof(pflag_package.stringArrayValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛstringArrayValue;
[GoMethodHost(typeof(pflag_package.stringSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛstringSliceValue;
[GoMethodHost(typeof(pflag_package.stringToInt64Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛstringToInt64Value;
[GoMethodHost(typeof(pflag_package.stringToIntValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛstringToIntValue;
[GoMethodHost(typeof(pflag_package.stringToStringValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛstringToStringValue;
[GoMethodHost(typeof(pflag_package.stringValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛstringValue;
[GoMethodHost(typeof(pflag_package.textValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛtextValue;
[GoMethodHost(typeof(pflag_package.timeValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛtimeValue;
[GoMethodHost(typeof(pflag_package.uint16Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛuint16Value;
[GoMethodHost(typeof(pflag_package.uint32Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛuint32Value;
[GoMethodHost(typeof(pflag_package.uint64Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛuint64Value;
[GoMethodHost(typeof(pflag_package.uint8Value)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛuint8Value;
[GoMethodHost(typeof(pflag_package.uintSliceValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛuintSliceValue;
[GoMethodHost(typeof(pflag_package.uintValue)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pflagᴛuintValue;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class pflagᴛFlag {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool defaultIsZeroValue(this ref Flag f) => pflag_package.defaultIsZeroValue⁔(ref f);
}
partial class pflagᴛFlagSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) GetBool(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetBool⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void BoolVar(this ж<FlagSet> Ꮡf, ж<bool> Ꮡp, @string name, bool value, @string usage) => pflag_package.BoolVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void BoolVarP(this ж<FlagSet> Ꮡf, ж<bool> Ꮡp, @string name, @string shorthand, bool value, @string usage) => pflag_package.BoolVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<bool> Bool(this ж<FlagSet> Ꮡf, @string name, bool value, @string usage) => pflag_package.Bool⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<bool> BoolP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, bool value, @string usage) => pflag_package.BoolP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void BoolFunc(this ж<FlagSet> Ꮡf, @string name, @string usage, Func<@string, error> fn) => pflag_package.BoolFunc⁔(Ꮡf, name, usage, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void BoolFuncP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, @string usage, Func<@string, error> fn) => pflag_package.BoolFuncP⁔(Ꮡf, name, shorthand, usage, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<bool>, error) GetBoolSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetBoolSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void BoolSliceVar(this ж<FlagSet> Ꮡf, ж<slice<bool>> Ꮡp, @string name, slice<bool> value, @string usage) => pflag_package.BoolSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void BoolSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<bool>> Ꮡp, @string name, @string shorthand, slice<bool> value, @string usage) => pflag_package.BoolSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<bool>> BoolSlice(this ж<FlagSet> Ꮡf, @string name, slice<bool> value, @string usage) => pflag_package.BoolSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<bool>> BoolSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<bool> value, @string usage) => pflag_package.BoolSliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GetBytesHex(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetBytesHex⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void BytesHexVar(this ж<FlagSet> Ꮡf, ж<slice<byte>> Ꮡp, @string name, slice<byte> value, @string usage) => pflag_package.BytesHexVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void BytesHexVarP(this ж<FlagSet> Ꮡf, ж<slice<byte>> Ꮡp, @string name, @string shorthand, slice<byte> value, @string usage) => pflag_package.BytesHexVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<byte>> BytesHex(this ж<FlagSet> Ꮡf, @string name, slice<byte> value, @string usage) => pflag_package.BytesHex⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<byte>> BytesHexP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<byte> value, @string usage) => pflag_package.BytesHexP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) GetBytesBase64(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetBytesBase64⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void BytesBase64Var(this ж<FlagSet> Ꮡf, ж<slice<byte>> Ꮡp, @string name, slice<byte> value, @string usage) => pflag_package.BytesBase64Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void BytesBase64VarP(this ж<FlagSet> Ꮡf, ж<slice<byte>> Ꮡp, @string name, @string shorthand, slice<byte> value, @string usage) => pflag_package.BytesBase64VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<byte>> BytesBase64(this ж<FlagSet> Ꮡf, @string name, slice<byte> value, @string usage) => pflag_package.BytesBase64⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<byte>> BytesBase64P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<byte> value, @string usage) => pflag_package.BytesBase64P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) GetCount(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetCount⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CountVar(this ж<FlagSet> Ꮡf, ж<nint> Ꮡp, @string name, @string usage) => pflag_package.CountVar⁔(Ꮡf, Ꮡp, name, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CountVarP(this ж<FlagSet> Ꮡf, ж<nint> Ꮡp, @string name, @string shorthand, @string usage) => pflag_package.CountVarP⁔(Ꮡf, Ꮡp, name, shorthand, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nint> Count(this ж<FlagSet> Ꮡf, @string name, @string usage) => pflag_package.Count⁔(Ꮡf, name, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nint> CountP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, @string usage) => pflag_package.CountP⁔(Ꮡf, name, shorthand, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (time.Duration, error) GetDuration(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetDuration⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void DurationVar(this ж<FlagSet> Ꮡf, ж<time.Duration> Ꮡp, @string name, time.Duration value, @string usage) => pflag_package.DurationVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void DurationVarP(this ж<FlagSet> Ꮡf, ж<time.Duration> Ꮡp, @string name, @string shorthand, time.Duration value, @string usage) => pflag_package.DurationVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Duration> Duration(this ж<FlagSet> Ꮡf, @string name, time.Duration value, @string usage) => pflag_package.Duration⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Duration> DurationP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, time.Duration value, @string usage) => pflag_package.DurationP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<time.Duration>, error) GetDurationSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetDurationSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void DurationSliceVar(this ж<FlagSet> Ꮡf, ж<slice<time.Duration>> Ꮡp, @string name, slice<time.Duration> value, @string usage) => pflag_package.DurationSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void DurationSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<time.Duration>> Ꮡp, @string name, @string shorthand, slice<time.Duration> value, @string usage) => pflag_package.DurationSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<time.Duration>> DurationSlice(this ж<FlagSet> Ꮡf, @string name, slice<time.Duration> value, @string usage) => pflag_package.DurationSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<time.Duration>> DurationSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<time.Duration> value, @string usage) => pflag_package.DurationSliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetNormalizeFunc(this ж<FlagSet> Ꮡf, Func<ж<FlagSet>, @string, NormalizedName> n) => pflag_package.SetNormalizeFunc⁔(Ꮡf, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Func<ж<FlagSet>, @string, NormalizedName> GetNormalizeFunc(this ref FlagSet f) => pflag_package.GetNormalizeFunc⁔(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static NormalizedName normalizeFlagName(this ж<FlagSet> Ꮡf, @string name) => pflag_package.normalizeFlagName⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static io.Writer Output(this ref FlagSet f) => pflag_package.Output⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ref FlagSet f) => pflag_package.Name⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetOutput(this ref FlagSet f, io.Writer output) => pflag_package.SetOutput⁔(ref f, output);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void VisitAll(this ref FlagSet f, Action<ж<Flag>> fn) => pflag_package.VisitAll⁔(ref f, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasFlags(this ref FlagSet f) => pflag_package.HasFlags⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool HasAvailableFlags(this ref FlagSet f) => pflag_package.HasAvailableFlags⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Visit(this ref FlagSet f, Action<ж<Flag>> fn) => pflag_package.Visit⁔(ref f, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Flag> Lookup(this ж<FlagSet> Ꮡf, @string name) => pflag_package.Lookup⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Flag> ShorthandLookup(this ref FlagSet f, @string name) => pflag_package.ShorthandLookup⁔(ref f, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<Flag> lookup(this ref FlagSet f, NormalizedName name) => pflag_package.lookup⁔(ref f, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (any, error) getFlagType(this ж<FlagSet> Ꮡf, @string name, @string ftype, Func<@string, (any, error)> convFunc) => pflag_package.getFlagType⁔(Ꮡf, name, ftype, convFunc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ArgsLenAtDash(this ref FlagSet f) => pflag_package.ArgsLenAtDash⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkDeprecated(this ж<FlagSet> Ꮡf, @string name, @string usageMessage) => pflag_package.MarkDeprecated⁔(Ꮡf, name, usageMessage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkShorthandDeprecated(this ж<FlagSet> Ꮡf, @string name, @string usageMessage) => pflag_package.MarkShorthandDeprecated⁔(Ꮡf, name, usageMessage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error MarkHidden(this ж<FlagSet> Ꮡf, @string name) => pflag_package.MarkHidden⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Set(this ж<FlagSet> Ꮡf, @string name, @string value) => pflag_package.Set⁔(Ꮡf, name, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetAnnotation(this ж<FlagSet> Ꮡf, @string name, @string key, slice<@string> values) => pflag_package.SetAnnotation⁔(Ꮡf, name, key, values);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Changed(this ж<FlagSet> Ꮡf, @string name) => pflag_package.Changed⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void PrintDefaults(this ref FlagSet f) => pflag_package.PrintDefaults⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string FlagUsagesWrapped(this ref FlagSet f, nint cols) => pflag_package.FlagUsagesWrapped⁔(ref f, cols);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string FlagUsages(this ref FlagSet f) => pflag_package.FlagUsages⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint NFlag(this ref FlagSet f) => pflag_package.NFlag⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Arg(this ref FlagSet f, nint i) => pflag_package.Arg⁔(ref f, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint NArg(this ref FlagSet f) => pflag_package.NArg⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> Args(this ref FlagSet f) => pflag_package.Args⁔(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Var(this ж<FlagSet> Ꮡf, Value value, @string name, @string usage) => pflag_package.Var⁔(Ꮡf, value, name, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static ж<Flag> VarPF(this ж<FlagSet> Ꮡf, Value value, @string name, @string shorthand, @string usage) => pflag_package.VarPF⁔(Ꮡf, value, name, shorthand, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void VarP(this ж<FlagSet> Ꮡf, Value value, @string name, @string shorthand, @string usage) => pflag_package.VarP⁔(Ꮡf, value, name, shorthand, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddFlag(this ж<FlagSet> Ꮡf, ж<Flag> Ꮡflag) => pflag_package.AddFlag⁔(Ꮡf, Ꮡflag);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddFlagSet(this ж<FlagSet> Ꮡf, ж<FlagSet> ᏑnewSet) => pflag_package.AddFlagSet⁔(Ꮡf, ᏑnewSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error fail(this ж<FlagSet> Ꮡf, error err) => pflag_package.fail⁔(Ꮡf, err);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void usage(this ж<FlagSet> Ꮡf) => pflag_package.usage⁔(Ꮡf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<@string> a, error err) parseLongArg(this ж<FlagSet> Ꮡf, @string s, slice<@string> args, parseFunc fn) => pflag_package.parseLongArg⁔(Ꮡf, s, args, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string outShorts, slice<@string> outArgs, error err) parseSingleShortArg(this ж<FlagSet> Ꮡf, @string shorthands, slice<@string> args, parseFunc fn) => pflag_package.parseSingleShortArg⁔(Ꮡf, shorthands, args, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<@string> a, error err) parseShortArg(this ж<FlagSet> Ꮡf, @string s, slice<@string> args, parseFunc fn) => pflag_package.parseShortArg⁔(Ꮡf, s, args, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ parseArgs(this ж<FlagSet> Ꮡf, slice<@string> args, parseFunc fn) => pflag_package.parseArgs⁔(Ꮡf, args, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Parse(this ж<FlagSet> Ꮡf, slice<@string> arguments) => pflag_package.Parse⁔(Ꮡf, arguments);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ParseAll(this ж<FlagSet> Ꮡf, slice<@string> arguments, Func<ж<Flag>, @string, error> fn) => pflag_package.ParseAll⁔(Ꮡf, arguments, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Parsed(this ref FlagSet f) => pflag_package.Parsed⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetInterspersed(this ref FlagSet f, bool interspersed) => pflag_package.SetInterspersed⁔(ref f, interspersed);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Init(this ref FlagSet f, @string name, ErrorHandling errorHandling) => pflag_package.Init⁔(ref f, name, errorHandling);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (float32, error) GetFloat32(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetFloat32⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float32Var(this ж<FlagSet> Ꮡf, ж<float32> Ꮡp, @string name, float32 value, @string usage) => pflag_package.Float32Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float32VarP(this ж<FlagSet> Ꮡf, ж<float32> Ꮡp, @string name, @string shorthand, float32 value, @string usage) => pflag_package.Float32VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<float32> Float32(this ж<FlagSet> Ꮡf, @string name, float32 value, @string usage) => pflag_package.Float32⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<float32> Float32P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, float32 value, @string usage) => pflag_package.Float32P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<float32>, error) GetFloat32Slice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetFloat32Slice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float32SliceVar(this ж<FlagSet> Ꮡf, ж<slice<float32>> Ꮡp, @string name, slice<float32> value, @string usage) => pflag_package.Float32SliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float32SliceVarP(this ж<FlagSet> Ꮡf, ж<slice<float32>> Ꮡp, @string name, @string shorthand, slice<float32> value, @string usage) => pflag_package.Float32SliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<float32>> Float32Slice(this ж<FlagSet> Ꮡf, @string name, slice<float32> value, @string usage) => pflag_package.Float32Slice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<float32>> Float32SliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<float32> value, @string usage) => pflag_package.Float32SliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (float64, error) GetFloat64(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetFloat64⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float64Var(this ж<FlagSet> Ꮡf, ж<float64> Ꮡp, @string name, float64 value, @string usage) => pflag_package.Float64Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float64VarP(this ж<FlagSet> Ꮡf, ж<float64> Ꮡp, @string name, @string shorthand, float64 value, @string usage) => pflag_package.Float64VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<float64> Float64(this ж<FlagSet> Ꮡf, @string name, float64 value, @string usage) => pflag_package.Float64⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<float64> Float64P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, float64 value, @string usage) => pflag_package.Float64P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<float64>, error) GetFloat64Slice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetFloat64Slice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float64SliceVar(this ж<FlagSet> Ꮡf, ж<slice<float64>> Ꮡp, @string name, slice<float64> value, @string usage) => pflag_package.Float64SliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Float64SliceVarP(this ж<FlagSet> Ꮡf, ж<slice<float64>> Ꮡp, @string name, @string shorthand, slice<float64> value, @string usage) => pflag_package.Float64SliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<float64>> Float64Slice(this ж<FlagSet> Ꮡf, @string name, slice<float64> value, @string usage) => pflag_package.Float64Slice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<float64>> Float64SliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<float64> value, @string usage) => pflag_package.Float64SliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Func(this ж<FlagSet> Ꮡf, @string name, @string usage, Func<@string, error> fn) => pflag_package.Func⁔(Ꮡf, name, usage, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FuncP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, @string usage, Func<@string, error> fn) => pflag_package.FuncP⁔(Ꮡf, name, shorthand, usage, fn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddGoFlag(this ж<FlagSet> Ꮡf, ж<goflag.Flag> Ꮡgoflag) => pflag_package.AddGoFlag⁔(Ꮡf, Ꮡgoflag);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddGoFlagSet(this ж<FlagSet> Ꮡf, ж<goflag.FlagSet> ᏑnewSet) => pflag_package.AddGoFlagSet⁔(Ꮡf, ᏑnewSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void CopyToGoFlagSet(this ref FlagSet f, ж<goflag.FlagSet> ᏑnewSet) => pflag_package.CopyToGoFlagSet⁔(ref f, ᏑnewSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nint, error) GetInt(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IntVar(this ж<FlagSet> Ꮡf, ж<nint> Ꮡp, @string name, nint value, @string usage) => pflag_package.IntVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IntVarP(this ж<FlagSet> Ꮡf, ж<nint> Ꮡp, @string name, @string shorthand, nint value, @string usage) => pflag_package.IntVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nint> Int(this ж<FlagSet> Ꮡf, @string name, nint value, @string usage) => pflag_package.Int⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nint> IntP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, nint value, @string usage) => pflag_package.IntP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int16, error) GetInt16(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt16⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int16Var(this ж<FlagSet> Ꮡf, ж<int16> Ꮡp, @string name, int16 value, @string usage) => pflag_package.Int16Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int16VarP(this ж<FlagSet> Ꮡf, ж<int16> Ꮡp, @string name, @string shorthand, int16 value, @string usage) => pflag_package.Int16VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int16> Int16(this ж<FlagSet> Ꮡf, @string name, int16 value, @string usage) => pflag_package.Int16⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int16> Int16P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, int16 value, @string usage) => pflag_package.Int16P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int32, error) GetInt32(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt32⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int32Var(this ж<FlagSet> Ꮡf, ж<int32> Ꮡp, @string name, int32 value, @string usage) => pflag_package.Int32Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int32VarP(this ж<FlagSet> Ꮡf, ж<int32> Ꮡp, @string name, @string shorthand, int32 value, @string usage) => pflag_package.Int32VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int32> Int32(this ж<FlagSet> Ꮡf, @string name, int32 value, @string usage) => pflag_package.Int32⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int32> Int32P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, int32 value, @string usage) => pflag_package.Int32P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<int32>, error) GetInt32Slice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt32Slice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int32SliceVar(this ж<FlagSet> Ꮡf, ж<slice<int32>> Ꮡp, @string name, slice<int32> value, @string usage) => pflag_package.Int32SliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int32SliceVarP(this ж<FlagSet> Ꮡf, ж<slice<int32>> Ꮡp, @string name, @string shorthand, slice<int32> value, @string usage) => pflag_package.Int32SliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<int32>> Int32Slice(this ж<FlagSet> Ꮡf, @string name, slice<int32> value, @string usage) => pflag_package.Int32Slice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<int32>> Int32SliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<int32> value, @string usage) => pflag_package.Int32SliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int64, error) GetInt64(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt64⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int64Var(this ж<FlagSet> Ꮡf, ж<int64> Ꮡp, @string name, int64 value, @string usage) => pflag_package.Int64Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int64VarP(this ж<FlagSet> Ꮡf, ж<int64> Ꮡp, @string name, @string shorthand, int64 value, @string usage) => pflag_package.Int64VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int64> Int64(this ж<FlagSet> Ꮡf, @string name, int64 value, @string usage) => pflag_package.Int64⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int64> Int64P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, int64 value, @string usage) => pflag_package.Int64P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<int64>, error) GetInt64Slice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt64Slice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int64SliceVar(this ж<FlagSet> Ꮡf, ж<slice<int64>> Ꮡp, @string name, slice<int64> value, @string usage) => pflag_package.Int64SliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int64SliceVarP(this ж<FlagSet> Ꮡf, ж<slice<int64>> Ꮡp, @string name, @string shorthand, slice<int64> value, @string usage) => pflag_package.Int64SliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<int64>> Int64Slice(this ж<FlagSet> Ꮡf, @string name, slice<int64> value, @string usage) => pflag_package.Int64Slice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<int64>> Int64SliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<int64> value, @string usage) => pflag_package.Int64SliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int8, error) GetInt8(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetInt8⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int8Var(this ж<FlagSet> Ꮡf, ж<int8> Ꮡp, @string name, int8 value, @string usage) => pflag_package.Int8Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Int8VarP(this ж<FlagSet> Ꮡf, ж<int8> Ꮡp, @string name, @string shorthand, int8 value, @string usage) => pflag_package.Int8VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int8> Int8(this ж<FlagSet> Ꮡf, @string name, int8 value, @string usage) => pflag_package.Int8⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<int8> Int8P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, int8 value, @string usage) => pflag_package.Int8P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<nint>, error) GetIntSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetIntSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IntSliceVar(this ж<FlagSet> Ꮡf, ж<slice<nint>> Ꮡp, @string name, slice<nint> value, @string usage) => pflag_package.IntSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IntSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<nint>> Ꮡp, @string name, @string shorthand, slice<nint> value, @string usage) => pflag_package.IntSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<nint>> IntSlice(this ж<FlagSet> Ꮡf, @string name, slice<nint> value, @string usage) => pflag_package.IntSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<nint>> IntSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<nint> value, @string usage) => pflag_package.IntSliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (net.IP, error) GetIP(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetIP⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPVar(this ж<FlagSet> Ꮡf, ж<net.IP> Ꮡp, @string name, net.IP value, @string usage) => pflag_package.IPVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPVarP(this ж<FlagSet> Ꮡf, ж<net.IP> Ꮡp, @string name, @string shorthand, net.IP value, @string usage) => pflag_package.IPVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<net.IP> IP(this ж<FlagSet> Ꮡf, @string name, net.IP value, @string usage) => pflag_package.IP⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<net.IP> IPP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, net.IP value, @string usage) => pflag_package.IPP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<net.IP>, error) GetIPSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetIPSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPSliceVar(this ж<FlagSet> Ꮡf, ж<slice<net.IP>> Ꮡp, @string name, slice<net.IP> value, @string usage) => pflag_package.IPSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<net.IP>> Ꮡp, @string name, @string shorthand, slice<net.IP> value, @string usage) => pflag_package.IPSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<net.IP>> IPSlice(this ж<FlagSet> Ꮡf, @string name, slice<net.IP> value, @string usage) => pflag_package.IPSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<net.IP>> IPSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<net.IP> value, @string usage) => pflag_package.IPSliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (net.IPMask, error) GetIPv4Mask(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetIPv4Mask⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPMaskVar(this ж<FlagSet> Ꮡf, ж<net.IPMask> Ꮡp, @string name, net.IPMask value, @string usage) => pflag_package.IPMaskVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPMaskVarP(this ж<FlagSet> Ꮡf, ж<net.IPMask> Ꮡp, @string name, @string shorthand, net.IPMask value, @string usage) => pflag_package.IPMaskVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<net.IPMask> IPMask(this ж<FlagSet> Ꮡf, @string name, net.IPMask value, @string usage) => pflag_package.IPMask⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<net.IPMask> IPMaskP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, net.IPMask value, @string usage) => pflag_package.IPMaskP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (net.IPNet, error) GetIPNet(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetIPNet⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPNetVar(this ж<FlagSet> Ꮡf, ж<net.IPNet> Ꮡp, @string name, net.IPNet value, @string usage) => pflag_package.IPNetVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPNetVarP(this ж<FlagSet> Ꮡf, ж<net.IPNet> Ꮡp, @string name, @string shorthand, net.IPNet value, @string usage) => pflag_package.IPNetVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<net.IPNet> IPNet(this ж<FlagSet> Ꮡf, @string name, net.IPNet value, @string usage) => pflag_package.IPNet⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<net.IPNet> IPNetP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, net.IPNet value, @string usage) => pflag_package.IPNetP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<net.IPNet>, error) GetIPNetSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetIPNetSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPNetSliceVar(this ж<FlagSet> Ꮡf, ж<slice<net.IPNet>> Ꮡp, @string name, slice<net.IPNet> value, @string usage) => pflag_package.IPNetSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void IPNetSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<net.IPNet>> Ꮡp, @string name, @string shorthand, slice<net.IPNet> value, @string usage) => pflag_package.IPNetSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<net.IPNet>> IPNetSlice(this ж<FlagSet> Ꮡf, @string name, slice<net.IPNet> value, @string usage) => pflag_package.IPNetSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<net.IPNet>> IPNetSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<net.IPNet> value, @string usage) => pflag_package.IPNetSliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetString(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetString⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringVar(this ж<FlagSet> Ꮡf, ж<@string> Ꮡp, @string name, @string value, @string usage) => pflag_package.StringVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringVarP(this ж<FlagSet> Ꮡf, ж<@string> Ꮡp, @string name, @string shorthand, @string value, @string usage) => pflag_package.StringVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<@string> String(this ж<FlagSet> Ꮡf, @string name, @string value, @string usage) => pflag_package.String⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<@string> StringP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, @string value, @string usage) => pflag_package.StringP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) GetStringArray(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetStringArray⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringArrayVar(this ж<FlagSet> Ꮡf, ж<slice<@string>> Ꮡp, @string name, slice<@string> value, @string usage) => pflag_package.StringArrayVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringArrayVarP(this ж<FlagSet> Ꮡf, ж<slice<@string>> Ꮡp, @string name, @string shorthand, slice<@string> value, @string usage) => pflag_package.StringArrayVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<@string>> StringArray(this ж<FlagSet> Ꮡf, @string name, slice<@string> value, @string usage) => pflag_package.StringArray⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<@string>> StringArrayP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<@string> value, @string usage) => pflag_package.StringArrayP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string>, error) GetStringSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetStringSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringSliceVar(this ж<FlagSet> Ꮡf, ж<slice<@string>> Ꮡp, @string name, slice<@string> value, @string usage) => pflag_package.StringSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<@string>> Ꮡp, @string name, @string shorthand, slice<@string> value, @string usage) => pflag_package.StringSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<@string>> StringSlice(this ж<FlagSet> Ꮡf, @string name, slice<@string> value, @string usage) => pflag_package.StringSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<@string>> StringSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<@string> value, @string usage) => pflag_package.StringSliceP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (map<@string, nint>, error) GetStringToInt(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetStringToInt⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringToIntVar(this ж<FlagSet> Ꮡf, ж<map<@string, nint>> Ꮡp, @string name, map<@string, nint> value, @string usage) => pflag_package.StringToIntVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringToIntVarP(this ж<FlagSet> Ꮡf, ж<map<@string, nint>> Ꮡp, @string name, @string shorthand, map<@string, nint> value, @string usage) => pflag_package.StringToIntVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<map<@string, nint>> StringToInt(this ж<FlagSet> Ꮡf, @string name, map<@string, nint> value, @string usage) => pflag_package.StringToInt⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<map<@string, nint>> StringToIntP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, map<@string, nint> value, @string usage) => pflag_package.StringToIntP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (map<@string, int64>, error) GetStringToInt64(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetStringToInt64⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringToInt64Var(this ж<FlagSet> Ꮡf, ж<map<@string, int64>> Ꮡp, @string name, map<@string, int64> value, @string usage) => pflag_package.StringToInt64Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringToInt64VarP(this ж<FlagSet> Ꮡf, ж<map<@string, int64>> Ꮡp, @string name, @string shorthand, map<@string, int64> value, @string usage) => pflag_package.StringToInt64VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<map<@string, int64>> StringToInt64(this ж<FlagSet> Ꮡf, @string name, map<@string, int64> value, @string usage) => pflag_package.StringToInt64⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<map<@string, int64>> StringToInt64P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, map<@string, int64> value, @string usage) => pflag_package.StringToInt64P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (map<@string, @string>, error) GetStringToString(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetStringToString⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringToStringVar(this ж<FlagSet> Ꮡf, ж<map<@string, @string>> Ꮡp, @string name, map<@string, @string> value, @string usage) => pflag_package.StringToStringVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void StringToStringVarP(this ж<FlagSet> Ꮡf, ж<map<@string, @string>> Ꮡp, @string name, @string shorthand, map<@string, @string> value, @string usage) => pflag_package.StringToStringVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<map<@string, @string>> StringToString(this ж<FlagSet> Ꮡf, @string name, map<@string, @string> value, @string usage) => pflag_package.StringToString⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<map<@string, @string>> StringToStringP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, map<@string, @string> value, @string usage) => pflag_package.StringToStringP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error GetText(this ж<FlagSet> Ꮡf, @string name, encoding.TextUnmarshaler @out) => pflag_package.GetText⁔(Ꮡf, name, @out);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void TextVar(this ж<FlagSet> Ꮡf, encoding.TextUnmarshaler p, @string name, encoding.TextMarshaler value, @string usage) => pflag_package.TextVar⁔(Ꮡf, p, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void TextVarP(this ж<FlagSet> Ꮡf, encoding.TextUnmarshaler p, @string name, @string shorthand, encoding.TextMarshaler value, @string usage) => pflag_package.TextVarP⁔(Ꮡf, p, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (time.Time, error) GetTime(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetTime⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void TimeVar(this ж<FlagSet> Ꮡf, ж<time.Time> Ꮡp, @string name, time.Time value, slice<@string> formats, @string usage) => pflag_package.TimeVar⁔(Ꮡf, Ꮡp, name, value, formats, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void TimeVarP(this ж<FlagSet> Ꮡf, ж<time.Time> Ꮡp, @string name, @string shorthand, time.Time value, slice<@string> formats, @string usage) => pflag_package.TimeVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, formats, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Time> Time(this ж<FlagSet> Ꮡf, @string name, time.Time value, slice<@string> formats, @string usage) => pflag_package.Time⁔(Ꮡf, name, value, formats, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<time.Time> TimeP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, time.Time value, slice<@string> formats, @string usage) => pflag_package.TimeP⁔(Ꮡf, name, shorthand, value, formats, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nuint, error) GetUint(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetUint⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void UintVar(this ж<FlagSet> Ꮡf, ж<nuint> Ꮡp, @string name, nuint value, @string usage) => pflag_package.UintVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void UintVarP(this ж<FlagSet> Ꮡf, ж<nuint> Ꮡp, @string name, @string shorthand, nuint value, @string usage) => pflag_package.UintVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nuint> Uint(this ж<FlagSet> Ꮡf, @string name, nuint value, @string usage) => pflag_package.Uint⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<nuint> UintP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, nuint value, @string usage) => pflag_package.UintP⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint16, error) GetUint16(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetUint16⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint16Var(this ж<FlagSet> Ꮡf, ж<uint16> Ꮡp, @string name, uint16 value, @string usage) => pflag_package.Uint16Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint16VarP(this ж<FlagSet> Ꮡf, ж<uint16> Ꮡp, @string name, @string shorthand, uint16 value, @string usage) => pflag_package.Uint16VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint16> Uint16(this ж<FlagSet> Ꮡf, @string name, uint16 value, @string usage) => pflag_package.Uint16⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint16> Uint16P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, uint16 value, @string usage) => pflag_package.Uint16P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint32, error) GetUint32(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetUint32⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint32Var(this ж<FlagSet> Ꮡf, ж<uint32> Ꮡp, @string name, uint32 value, @string usage) => pflag_package.Uint32Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint32VarP(this ж<FlagSet> Ꮡf, ж<uint32> Ꮡp, @string name, @string shorthand, uint32 value, @string usage) => pflag_package.Uint32VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint32> Uint32(this ж<FlagSet> Ꮡf, @string name, uint32 value, @string usage) => pflag_package.Uint32⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint32> Uint32P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, uint32 value, @string usage) => pflag_package.Uint32P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint64, error) GetUint64(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetUint64⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint64Var(this ж<FlagSet> Ꮡf, ж<uint64> Ꮡp, @string name, uint64 value, @string usage) => pflag_package.Uint64Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint64VarP(this ж<FlagSet> Ꮡf, ж<uint64> Ꮡp, @string name, @string shorthand, uint64 value, @string usage) => pflag_package.Uint64VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint64> Uint64(this ж<FlagSet> Ꮡf, @string name, uint64 value, @string usage) => pflag_package.Uint64⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint64> Uint64P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, uint64 value, @string usage) => pflag_package.Uint64P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint8, error) GetUint8(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetUint8⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint8Var(this ж<FlagSet> Ꮡf, ж<uint8> Ꮡp, @string name, uint8 value, @string usage) => pflag_package.Uint8Var⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Uint8VarP(this ж<FlagSet> Ꮡf, ж<uint8> Ꮡp, @string name, @string shorthand, uint8 value, @string usage) => pflag_package.Uint8VarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint8> Uint8(this ж<FlagSet> Ꮡf, @string name, uint8 value, @string usage) => pflag_package.Uint8⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<uint8> Uint8P(this ж<FlagSet> Ꮡf, @string name, @string shorthand, uint8 value, @string usage) => pflag_package.Uint8P⁔(Ꮡf, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<nuint>, error) GetUintSlice(this ж<FlagSet> Ꮡf, @string name) => pflag_package.GetUintSlice⁔(Ꮡf, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void UintSliceVar(this ж<FlagSet> Ꮡf, ж<slice<nuint>> Ꮡp, @string name, slice<nuint> value, @string usage) => pflag_package.UintSliceVar⁔(Ꮡf, Ꮡp, name, value, usage);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void UintSliceVarP(this ж<FlagSet> Ꮡf, ж<slice<nuint>> Ꮡp, @string name, @string shorthand, slice<nuint> value, @string usage) => pflag_package.UintSliceVarP⁔(Ꮡf, Ꮡp, name, shorthand, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<nuint>> UintSlice(this ж<FlagSet> Ꮡf, @string name, slice<nuint> value, @string usage) => pflag_package.UintSlice⁔(Ꮡf, name, value, usage);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<slice<nuint>> UintSliceP(this ж<FlagSet> Ꮡf, @string name, @string shorthand, slice<nuint> value, @string usage) => pflag_package.UintSliceP⁔(Ꮡf, name, shorthand, value, usage);
}
partial class pflagᴛInvalidSyntaxError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref InvalidSyntaxError e) => pflag_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetSpecifiedFlag(this ref InvalidSyntaxError e) => pflag_package.GetSpecifiedFlag⁔(ref e);
}
partial class pflagᴛInvalidValueError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref InvalidValueError e) => pflag_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Unwrap(this ref InvalidValueError e) => pflag_package.Unwrap⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Flag> GetFlag(this ref InvalidValueError e) => pflag_package.GetFlag⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetValue(this ref InvalidValueError e) => pflag_package.GetValue⁔(ref e);
}
partial class pflagᴛNotExistError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref NotExistError e) => pflag_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetSpecifiedName(this ref NotExistError e) => pflag_package.GetSpecifiedName⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetSpecifiedShortnames(this ref NotExistError e) => pflag_package.GetSpecifiedShortnames⁔(ref e);
}
partial class pflagᴛValueRequiredError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref ValueRequiredError e) => pflag_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Flag> GetFlag(this ref ValueRequiredError e) => pflag_package.GetFlag⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetSpecifiedName(this ref ValueRequiredError e) => pflag_package.GetSpecifiedName⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string GetSpecifiedShortnames(this ref ValueRequiredError e) => pflag_package.GetSpecifiedShortnames⁔(ref e);
}
partial class pflagᴛboolSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref boolSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref boolSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref boolSliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool, error) fromString(this ref boolSliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref boolSliceValue s, bool val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref boolSliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref boolSliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref boolSliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛboolValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref boolValue b, @string s) => pflag_package.Set⁔(ref b, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref boolValue b) => pflag_package.Type⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref boolValue b) => pflag_package.String⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsBoolFlag(this ref boolValue b) => pflag_package.IsBoolFlag⁔(ref b);
}
partial class pflagᴛboolfuncValue {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Set(this boolfuncValue f, @string s) => pflag_package.Set⁔(f, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this boolfuncValue f) => pflag_package.Type⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this boolfuncValue f) => pflag_package.String⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsBoolFlag(this boolfuncValue f) => pflag_package.IsBoolFlag⁔(f);
}
partial class pflagᴛbytesBase64Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this bytesBase64Value bytesBase64) => pflag_package.String⁔(bytesBase64);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref bytesBase64Value bytesBase64, @string value) => pflag_package.Set⁔(ref bytesBase64, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref bytesBase64Value _) => pflag_package.Type⁔(ref _);
}
partial class pflagᴛbytesHexValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this bytesHexValue bytesHex) => pflag_package.String⁔(bytesHex);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref bytesHexValue bytesHex, @string value) => pflag_package.Set⁔(ref bytesHex, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref bytesHexValue _) => pflag_package.Type⁔(ref _);
}
partial class pflagᴛcountValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref countValue i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref countValue i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref countValue i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛdurationSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref durationSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref durationSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref durationSliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (time.Duration, error) fromString(this ref durationSliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref durationSliceValue s, time.Duration val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref durationSliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref durationSliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref durationSliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛdurationValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref durationValue d, @string s) => pflag_package.Set⁔(ref d, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref durationValue d) => pflag_package.Type⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ж<durationValue> Ꮡd) => pflag_package.String⁔(Ꮡd);
}
partial class pflagᴛflagValueWrapper {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string String(this ref flagValueWrapper v) => pflag_package.String⁔(ref v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Set(this ref flagValueWrapper v, @string s) => pflag_package.Set⁔(ref v, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref flagValueWrapper v) => pflag_package.Type⁔(ref v);
}
partial class pflagᴛfloat32SliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref float32SliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref float32SliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref float32SliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (float32, error) fromString(this ref float32SliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref float32SliceValue s, float32 val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref float32SliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref float32SliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref float32SliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛfloat32Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref float32Value f, @string s) => pflag_package.Set⁔(ref f, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref float32Value f) => pflag_package.Type⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref float32Value f) => pflag_package.String⁔(ref f);
}
partial class pflagᴛfloat64SliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref float64SliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref float64SliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref float64SliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (float64, error) fromString(this ref float64SliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref float64SliceValue s, float64 val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref float64SliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref float64SliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref float64SliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛfloat64Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref float64Value f, @string s) => pflag_package.Set⁔(ref f, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref float64Value f) => pflag_package.Type⁔(ref f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref float64Value f) => pflag_package.String⁔(ref f);
}
partial class pflagᴛfuncValue {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Set(this funcValue f, @string s) => pflag_package.Set⁔(f, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this funcValue f) => pflag_package.Type⁔(f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this funcValue f) => pflag_package.String⁔(f);
}
partial class pflagᴛint16Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref int16Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref int16Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref int16Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛint32SliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref int32SliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref int32SliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref int32SliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int32, error) fromString(this ref int32SliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref int32SliceValue s, int32 val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref int32SliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref int32SliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref int32SliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛint32Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref int32Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref int32Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref int32Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛint64SliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref int64SliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref int64SliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref int64SliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) fromString(this ref int64SliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref int64SliceValue s, int64 val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref int64SliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref int64SliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref int64SliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛint64Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref int64Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref int64Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref int64Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛint8Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref int8Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref int8Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref int8Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛintSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref intSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref intSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref intSliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref intSliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref intSliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref intSliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛintValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref intValue i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref intValue i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref intValue i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛipMaskValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref ipMaskValue i) => pflag_package.String⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref ipMaskValue i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref ipMaskValue i) => pflag_package.Type⁔(ref i);
}
partial class pflagᴛipNetSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref ipNetSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref ipNetSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref ipNetSliceValue s) => pflag_package.String⁔(ref s);
}
partial class pflagᴛipNetValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ipNetValue ipnet) => pflag_package.String⁔(ipnet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref ipNetValue ipnet, @string value) => pflag_package.Set⁔(ref ipnet, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref ipNetValue _) => pflag_package.Type⁔(ref _);
}
partial class pflagᴛipSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref ipSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref ipSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref ipSliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.IP, error) fromString(this ref ipSliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref ipSliceValue s, net.IP val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref ipSliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref ipSliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref ipSliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛipValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref ipValue i) => pflag_package.String⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref ipValue i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref ipValue i) => pflag_package.Type⁔(ref i);
}
partial class pflagᴛstringArrayValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringArrayValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref stringArrayValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref stringArrayValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref stringArrayValue s) => pflag_package.GetSlice⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref stringArrayValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringArrayValue s) => pflag_package.String⁔(ref s);
}
partial class pflagᴛstringSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref stringSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringSliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref stringSliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref stringSliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref stringSliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛstringToInt64Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringToInt64Value s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref stringToInt64Value s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringToInt64Value s) => pflag_package.String⁔(ref s);
}
partial class pflagᴛstringToIntValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringToIntValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref stringToIntValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringToIntValue s) => pflag_package.String⁔(ref s);
}
partial class pflagᴛstringToStringValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringToStringValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref stringToStringValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringToStringValue s) => pflag_package.String⁔(ref s);
}
partial class pflagᴛstringValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref stringValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref stringValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref stringValue s) => pflag_package.String⁔(ref s);
}
partial class pflagᴛtextValue {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Set(this textValue v, @string s) => pflag_package.Set⁔(v, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static any Get(this textValue v) => pflag_package.Get⁔(v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string String(this textValue v) => pflag_package.String⁔(v);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Type(this textValue v) => pflag_package.Type⁔(v);
}
partial class pflagᴛtimeValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref timeValue d, @string s) => pflag_package.Set⁔(ref d, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref timeValue d) => pflag_package.Type⁔(ref d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref timeValue d) => pflag_package.String⁔(ref d);
}
partial class pflagᴛuint16Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref uint16Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref uint16Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref uint16Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛuint32Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref uint32Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref uint32Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref uint32Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛuint64Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref uint64Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref uint64Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref uint64Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛuint8Value {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref uint8Value i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref uint8Value i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref uint8Value i) => pflag_package.String⁔(ref i);
}
partial class pflagᴛuintSliceValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref uintSliceValue s, @string val) => pflag_package.Set⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref uintSliceValue s) => pflag_package.Type⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref uintSliceValue s) => pflag_package.String⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nuint, error) fromString(this ref uintSliceValue s, @string val) => pflag_package.fromString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string toString(this ref uintSliceValue s, nuint val) => pflag_package.toString⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Append(this ref uintSliceValue s, @string val) => pflag_package.Append⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Replace(this ref uintSliceValue s, slice<@string> val) => pflag_package.Replace⁔(ref s, val);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> GetSlice(this ref uintSliceValue s) => pflag_package.GetSlice⁔(ref s);
}
partial class pflagᴛuintValue {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Set(this ref uintValue i, @string s) => pflag_package.Set⁔(ref i, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Type(this ref uintValue i) => pflag_package.Type⁔(ref i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref uintValue i) => pflag_package.String⁔(ref i);
}
// </MethodForwarders>
