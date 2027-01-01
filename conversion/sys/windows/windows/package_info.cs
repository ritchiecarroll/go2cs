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
using net = go.net_package;
using syscall = go.syscall_package;
// </ImportedTypeAliases>

using go;
using static go.golang.org.x.sys.windows_package;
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
[assembly: GoDynamicTypeLift("7374727563747b6f6e63652073796e632e4f6e63653b20616464722075696e747074723b20657272206572726f727d", "connectExFuncᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6f6e63652073796e632e4f6e63653b2073656e64416464722075696e747074723b2072656376416464722075696e747074723b20657272206572726f727d", "sendRecvMsgFuncᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e4f6e63653b207620626f6f6c7d", "canDoSearchSystem32Onceᴛ1")]
[assembly: GoTypeAlias("Errno", "go.syscall_package.Errno")]
[assembly: GoTypeAlias("ResourceIDOrString", "object")]
[assembly: GoTypeAlias("Signal", "go.syscall_package.Signal")]
[assembly: GoTypeAlias("SysProcAttr", "go.syscall_package.SysProcAttr")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<CONFIGRET, error>]
[assembly: GoImplement<DLLError, error>(Pointer = true)]
[assembly: GoImplement<NTStatus, error>]
[assembly: GoImplement<SockaddrBth, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrInet4, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrInet6, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrUnix, Sockaddr>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(33, "8a61a66774835dae")]
[assembly: go.golib.GoInlineArrayType("DEVPROPGUID")]
[assembly: go.golib.GoInlineArrayType("DEVPROPKEY")]
[assembly: go.golib.GoInlineArrayType("DevInfoData")]
[assembly: go.golib.GoInlineArrayType("DevInfoListDetailData")]
[assembly: go.golib.GoInlineArrayType("DevInstallParams")]
[assembly: go.golib.GoInlineArrayType("DrvInfoData")]
[assembly: go.golib.GoInlineArrayType("DrvInfoDetailData")]
[assembly: go.golib.GoInlineArrayType("Filetime")]
[assembly: go.golib.GoInlineArrayType("GUID")]
[assembly: go.golib.GoInlineArrayType("IPMreq")]
[assembly: go.golib.GoInlineArrayType("IpAddressPrefix")]
[assembly: go.golib.GoInlineArrayType("KNOWNFOLDERID")]
[assembly: go.golib.GoInlineArrayType("LUID")]
[assembly: go.golib.GoInlineArrayType("LUIDAndAttributes")]
[assembly: go.golib.GoInlineArrayType("MibIfRow")]
[assembly: go.golib.GoInlineArrayType("MibIfRow2")]
[assembly: go.golib.GoInlineArrayType("MibIpForwardRow2")]
[assembly: go.golib.GoInlineArrayType("MibIpInterfaceRow")]
[assembly: go.golib.GoInlineArrayType("ModuleEntry32")]
[assembly: go.golib.GoInlineArrayType("OsVersionInfoEx")]
[assembly: go.golib.GoInlineArrayType("ProcessEntry32")]
[assembly: go.golib.GoInlineArrayType("RawSockaddr")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrBth")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrInet")]
[assembly: go.golib.GoInlineArrayType("SidIdentifierAuthority")]
[assembly: go.golib.GoInlineArrayType("Systemtime")]
[assembly: go.golib.GoInlineArrayType("Timezoneinformation")]
[assembly: go.golib.GoInlineArrayType("Tokenprivileges")]
[assembly: go.golib.GoInlineArrayType("WSAProtocolChain")]
[assembly: go.golib.GoInlineArrayType("WSAProtocolInfo")]
[assembly: go.golib.GoInlineArrayType("mountPointReparseBuffer")]
[assembly: go.golib.GoInlineArrayType("symbolicLinkReparseBuffer")]
[assembly: go.golib.GoInlineArrayType("win32finddata1")]
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(ACL))]
[assembly: GoFieldAccess(typeof(ClassInstallHeader))]
[assembly: GoFieldAccess(typeof(DLL))]
[assembly: GoFieldAccess(typeof(DevInfoData))]
[assembly: GoFieldAccess(typeof(DevInfoListDetailData))]
[assembly: GoFieldAccess(typeof(DevInstallParams))]
[assembly: GoFieldAccess(typeof(DrvInfoData))]
[assembly: GoFieldAccess(typeof(DrvInfoDetailData))]
[assembly: GoFieldAccess(typeof(LazyDLL))]
[assembly: GoFieldAccess(typeof(LazyProc))]
[assembly: GoFieldAccess(typeof(OsVersionInfoEx))]
[assembly: GoFieldAccess(typeof(ProcThreadAttributeListContainer))]
[assembly: GoFieldAccess(typeof(ProcessEntry32))]
[assembly: GoFieldAccess(typeof(RawSockaddrInet4))]
[assembly: GoFieldAccess(typeof(RawSockaddrInet6))]
[assembly: GoFieldAccess(typeof(RawSockaddrUnix))]
[assembly: GoFieldAccess(typeof(SECURITY_DESCRIPTOR))]
[assembly: GoFieldAccess(typeof(SockaddrBth))]
[assembly: GoFieldAccess(typeof(SockaddrInet4))]
[assembly: GoFieldAccess(typeof(SockaddrInet6))]
[assembly: GoFieldAccess(typeof(SockaddrUnix))]
[assembly: GoFieldAccess(typeof(Tokenprivileges))]
[assembly: GoFieldAccess(typeof(mountPointReparseBuffer))]
[assembly: GoFieldAccess(typeof(reparseDataBuffer))]
[assembly: GoFieldAccess(typeof(symbolicLinkReparseBuffer))]
[assembly: GoFieldAccess(typeof(syscall_package.RawSockaddrAny))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/dll_windows.go", "dll_windows.cs", "AA8qxgAKEpQABhqigoKUooLcuKiCgoKUqrKCgpSiguzKqIKCgpSqopKCguzKqIKCgpSoggAIGIIAAhiiAAoqpoKUgoKCrIKCgpSUgqqCqIKCgrqigqiCroKsggAJIKaCgoKCgoKUgoKYpqiCgoK+ooIAAhiyggAKEAAAEqaCgqaCgoKmAAIUgoKCgoKCioKClKaSgpQ=", "", "", "52=Error/1/1/3;85=Error/1/1/3;115=Error/1/1/3")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/env_windows.go", "env_windows.cs", "AAscgqaCpoKmgqyigoKClIKChIKCpoKClLaC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/exec_windows.go", "exec_windows.cs", "AAsugoKUgoKClLTGgpSCpoKCgoKUgoKUgrSCtIKClIKCtJSCgoKUgpSsooIAAhKCgoKCjIKmgoKCgoKCiJSUlIaUpoKIlK6igpSCgpSCgoKUlIKClAADGrKCgqaCqKKCgpSCgoKCgpSCzIKCgoKClJSCgpaCgoKUqIKCqIKCgoKogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/race0.go", "race0.cs", "AAwepqam")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/security_windows.go", "security_windows.cs", "ABlAgoKClIKCgoKClIKUggAfWJKSkpKSkgA4pAGCgoKClIKClIKssoKUgoKUgoKCgqaCgoKCgoKCgpSClILMgoKCgpSCqIKogoKCgoKUqIKogqqCgpSogqiCqIKssoKCgoKmgoKCgoKCgpSClIIAf4oCgqqCgoKCgoKClIKUggBxjAKCAAcSou6CAARKgoKCrIKsgqyCqIKogoKCgoKClIKUgsyCgoKUqIKCgpSsgoKClKqCgoKCgoKUgpSCzIKCgoKClKiCgoKCgpSqgoKCgoKClIKUAAMQgoKCgoKClIKUvIKCgoKCgpSClLqCgoKUqLKChJQA2QHGBIKsgqyCrIIAGXrCgqiCqLKCqKKswoKCgpSogqzCgoKClKiCqMKCqIKowoKogqiCqIKqgoKCgpSCqLKCgpSCgpTClMikpIKCgqa8gpSClIKUggABEJSEmIKClIKUgpSClIKUgpSCgoKUqLKCgpSCgpSCgsikpIKUgqaCgoKCpoqCgoKCqoKCgoKUgqqCgoKClIKsgoKCgpSClIKsgoKCgoKUgoKUgoKUgqiygoKqgoKClIKCgpSCgoI=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/setupapi_windows.go", "setupapi_windows.cs", "AJcB0gKChJSmgqaCgoKUggA5fIKmgoKClIIASeQBgoKCAC10gqaCgoKUgqaCpoKCgpSCpoKmgoKClIKogoKUgqaClIKmgpSCpgAOIIKElKaCpoKmgqaigoKmpqKUgoKCgoKClLgACAaigoqogoKClIKCgrgAd8ACgoKUpoKmgoKCgpQAcPQBsoKCgoKmrIKClKiCrLKCgqaCgoKCuIKUqIKsgoKUqIKugqyCrIKsgoKUqIKsgoKUqIKsgqyCgoKCgoKCgpSClIK6gqyCrLKCgoKCpoKCgoKmroKugqyygoKCgoKClIKUlIKCpL6ygoKCgoKClIKUuIKUgoKkgoKUgoKUgoKCgpSClMakpKSCgoKCgpSUgqSkAAoKgooACAiCiqaCgoKmqIKsgqiCqKKCgpSCgqyCgpSogqyCgoKCgoKUgpS6gq6CrIKugqyylIKCgoK4goKmgqyCgoKmgoKCgriCgoKCgpSClL6CgpSogq6CrIKCgpQAAhCCgoKUgoKCgIKkgoCCgoK2goKCgpSUgpSqgoKClA==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/str.go", "str.cs", "AAgSgoKUgoKCgoKUgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/syscall.go", "syscall.cs", "AA1KgoKUgoKsgoKClKqCgpSsooKUgqiCgqbOgqaCpoKmgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/syscall_windows.go", "syscall_windows.cs", "AD6aAYKCgpSsgqqCrJqCgoKUrKKClIKogoKUppqCrIIAAqYFgqoAARCCqpiygoKClKaUgoKCgqaigpSCgpSClLS0tIKUgoKUgoKClIKUtLS0tLSCgpSCpoKCgoKElJSmgoKUgoKClKaigoKClJSmooKUgoKU2oKClLS0tIKEgoKUgoKUpoLIoqKWgoLKgoKCgpSmooKClKaigoKUpqKCgpSmooKClKaigoKUgoKUpoKSgoKClKaC5oKIgqaigoKCpoKClJKCgpSCgqaCgpSCgpSmgpSCgoKmgoKUgoKUpoKUgoKCpoKmgoKClIKClIKUlKaCpoKmgqaKgoKUADDoAaKClIKCgoKCAAkUooKUgoKCgoKCAAwaooKCgpSClIKCloKClISEpgAQJKKC3KailIKCjAACEIKClIKmgoKCgoKmgoKCgoKCpKaCgpSmgoKmooKClKaigoKUpqKCgpSmsoKCgpSmsoKCgpSmgqaCpqKCgoKCgqamggALEoKCgoKClIKC7oKmogAIAoKClKamgoKClIKClAAMFIKCgoKClIKC7oKU7oKmgoKClAAIAoKUpoKCgpQACAKClAANHpSUlJSUlJSUAAYSlKKCgqqUwoKCgoKClIKmooKClKYAFTqCgoKCpqKCpqKmgqaCpoaCgpSCppQAAxKCgoKUpqKCgoKUpoKCgpSCgoKClIKClIKCyoKCgpSogoKUgoKClIKCgoKUgqiClIKUlIKCgoKmgoKUgoK0goK4pJSqgoKCgpSCgpSogoKCgpSqooKCgpSqgqqCgoKClIKqgoKKgqrCgoKogqiCqIKogqaCgoKCgoKClIKUgoKUgpSCgoKCgqa4oqaCgqaCppSCgoKClpSugoKClIKClAAGEIamgq6CgoKCloKUgqiCgqaCqIKCkoKClKKClKSUlIKClIKClIKCgqaygoKUgoKUgoKUggAEEIKogqqCqoKogqqCqoKqgqiCgoKmggAHGKaopg==", "1189-1204:1;1240-1265:1;1758-1770:1")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/types_windows.go", "types_windows.cs", "AC5kAL8E/gqSkpQADiyCpqKCggAWMoSEhIKmpISEgoIAHE6CgoKCgoKCgpaCANwG4A7+/gCFAtYEgoKCgpQA6QGaBII=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/zknownfolderids_windows.go", "zknownfolderids_windows.cs", "AAgQgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoI=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/windows/zsyscall_windows.go", "zsyscall_windows.cs", "AA4ygpSkqqiCgoKCgoKCgoKCgoKCgoKCgoKCgoKChIKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgoKCgpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKSkpKWosKCpqLigqai4oKmooKCpqKCgpTigpSmooKClOKClKaiwoKUpqIADgKClKaiooKUpqIADgKClKaiwoKUpqKCgpSmoqKClKai4oKUpqLCgpSmooKCgpSmouKClKaiwoKUpqLCgpSmooKClAAQAoKUprIAEAKCgpSmouKClKai4oKUpqKigpSmooKClKaigoKUpqKCgpSmosKClKai4oKUpqIACgKClKaiwoKmoqKClKaiwoKUpqKigqaigoKClKaiAAwCgpSmouKClKaigoKUgoKUAAgCgoKClKaigoKU4oKClKaiooKmooKClOKCgpSmosKClKaigoKUgoKUAAgCgoKClKaiAAoCgpSmoqKCpqKigqaiooKmosKClKaigoKUpqKigpSmooKClIKClMKClKaygoKClKaiooKmoqKCpqKigqaiAA4CgpSmogAOAoKUpqLigpSmogAWAoKUpqLigpSmoqKClKaiooKUprLCgoKUprKigoKUpqKCgpSigpSmosKClKaiwoKUpqKCgpSigpSmosKClKaiooKUpqLCgpSmooKClKaiAAwCgpSmooKClIKClIKClKaiwoKUpqIAFgKClKaiAAoCgpSmssKCgpSmsqKCgpSmosKClKaigoKUpqLigpSmoqKClKaigoKClKaiAAoCgpSmoqKClKaigoKUgoKUwoKUpqKCgpTCgpSmooKClMKClKaCwqaigoKUgoKUwoKUpqIACAKClKaiooKUpqKigpSmoqKClKaiooKUpqKigpSmosKClKaigoKUprKigoKUpqKigpSmoqKCprKigoKUprLCgoKUprLCgoKUpqLCgqaCoqaiooKUpqIACAKClKai4oKmsoKCgpSmsqKCgpSmouKClKaygoKUAAoCgoKUpqIACAKClKaiAAoCgpSmogAOAoKUpqIACgKClKaywoKClKaiwoKmooKCgpSmogAIAoKUpoKipqKigpSmoqKClKaigoKUpoKipqLCgpSmosKClKaiwoKUpqKigpSmoqKClKaiooKUpqKigpSmoqKClKaiooKUpqKigpSmoqKClKaiooKUpqKCgpTCgpSmooKClMKClKaigoKUwoKUprKigoKUpqKCgpSmooKClKaiooKUpqKCgpSmosKClKaikoKUpoKCpqKygpSmosKClKaywoKClKaywoKClKaywoKClKaywoKClKaiwoKUprKSgoKUprLCgoKUprLCgoKUprKCgpTCgoKUprLCgoKUpqLigpSmooKClAAQAoKUpqKigpSmosKClKaygoKClKaiwoKUpqKigpSmgqKmoqKClKaiAAkCgpSmooKClKaigoKUooKUpqKCgpSmgoKmssKCgpSmooKClKaigoKUprKCgoKUprKCgpSigoKUprLCgoKUprLCgoKUprKigoKUpqKCgpSmoqKClKaiooKUpqKigpSmsoKCgpSmooKClKaigoKUpqKCgpSmooKClKaigoKUprKCgpTCgoKUpqKigpSmooKClKaigoKUpqKCgqaigoKmoqKClKaiooKUpqKigpSmooKCpqLCgpSmosKClKaygoKClKaiooKUprKCgoKUpqKigpSmsqKCgpSmooKCpqKCgqaiAAgCgpSmoqKCprKCgoKUprLCgoKUpqKigpSmosKClKayooKClKaiooKUpqKigpSmouKClKaygoKClKayooKClKay4oKClKaigoKmooKClKayooKClKaygoKClKaywoKClKaigoKmsqKCgpSmosKClKaiooKUpqIACgKClKaiAAgCgpSmoqKClKaiooKUpqKCgpTSgpSmsoKCgpSmsoKCgpSmsqKCgpSmsoKCgpSmouKClKaiwoKUpqIACAKClKaC4qai8oKUprLCgoKUpoKiprKCgoKUprKigoKUpqLigpSmgqKmgqKmsqKCgpSmsqKCgpSmouKClKaigoKmsqKCgpSmouKClKaygoKClKaiAAoCgpSmogAMAoKUpqLCgpSmosKClKai4oKUprKigoKUpqLCgpSmooKCprKCgpSigoKUpqKCgpTCgpSmsoKCgpSmsqKCgpSmsoKCgpSmsqKCgpSmsoKCgpSmsoKCgpSmsoKCgpSmorKClKaygoKClKaygoKClKaiooKUpqKigpSmosKClKaiwoKUprLCgoKUprKCgpSigoKUprKCgpSigoKUprKCgpSCgoKUprKCgpSCgoKUpqKygpSmoqKClKaiooKUpqKigpSmooKClKaigoKUprLCgoKUpqLCgpSmoqKClKai4oKUpqKCgpTygpSmooKClPKClKaiwoKUpqKCgpSmoqKClKaigoKUpqKCgpSmooKClKaygoKClKaigoKUpqKCgpSmoqKClKaiooKUpqKCgpSmooKClKaigoKUpqKCgpSmoqKClKaigoKUpqKCgoKUpqKigpSmooKClKaiwoKUpqKCgqaigoKUpqKigpSmopKClKaiooKUprKigoKUpqLigpSmooKClKaigoKUprKCgoKUpqLigpSmooKClKaigoKUgoKUpqKCgpSmooKClKaigoKUpqLCgpSmosKClKaigoKUprKCgoKUpqKCgpSCgqaigoKUpqKCgpSmoqKClKaiooKUpqKygpSmooKClKaiAAgCgpSmsoKCgpSmooKClKaigoKUpqKigpSmoqKClKaiooKUpqKigpSmooKClKaigoKmotKClKaygoKUgoKClKaygoKClKai4oKUpqKCgpTygpSmosKClKai8oKUpoIACgKmotKClKaiooKUpqLigpSmogAKAoKUpqLigpSmogAIAoKUpqIACAKClKaigoKUgoKUAAgCgpSmosKClKaiwoKUpqLCgpSmosKClKaiwoKUpqKigpSmoqKClKaiooKmoqKClKaiooKmogAIAoKUpqIACAKClKaigoKmguKmoqKClKaCwqaCwqaigoKmosKClKaiooKUpqIACAKClKaigoKUpoKipoKCpqLCgqaiwoKUpqLCgpSmosKClKaiooKUpqKigpSmoqKClKaigoKUpqKCgpSigpSmooKClIKmosKClKai4oKUpqKigpSmoqKClKaigoKUpqIACAKClKaiAAgCgpSmssKCgpSmogAIAoKUpqKCgpSmoqKClKaiooKUpqLCgpSmsuKCgpSmouKClKaiooKUpqLCgpSmouKClKaiAAoCgpSmogAIAoKUpqIACAKClKaiooKUpqLCgpSmsqKCgpSmosKClKaiwoKUpqLCgpSmoqKClKaiwoKUpqKigpSmssKCgpSmosKClKaiAAgCgpSmgqKmoqKClKaigoKUprKigoKUpqKCgqaigoKmoqKClKaigoKmooKCprKigoKUpqKCgqaigoKmooKCprKigoKUprLCgoKUpqLCgqaigoKUpqKCgpSigpSmoqKClKaiwoKUprKCgoKUprLCgoKUpqKCgoKUpqLCgpSmooKCgpSmogAIAoKUpqKCgpSmooKClKaiwoKUpoKipqIACAKClKaigoKUpqKigpSmsuKCgpSmooKClPKClKaiAAkCgpSmosKClKaigoKUpqLCgpSmogALAoKUpqIADwKClKaiAAkCgpSmogALAoKUprKigoKUpqKigpSmoqKClKaigoKUpqKigpSmsoKCgpSmsqKCgpSmosKClKaygoKClKayooKClKaygoKClIKCgpSmssKCgpSmosKClKaiwoKUpqKCgpSmooKCprKCgpTigoKUpqKCgpTCgpSmoqKClKaigoKUprKCgoKUpqLCgpSmgoKmoqKClA==")]
// </GoSourcePositionMaps>

namespace go.golang.org.x.sys;

using static go.golang.org.x.sys.windows_package;
using net = go.net_package;
using syscall = go.syscall_package;
using ꓸꓸꓸuintptr = variadic<uintptr>;

[GoPackage("windows", ImportPath = "golang.org/x/sys/windows")]
public static partial class windows_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("_FILE_END_OF_FILE_INFO")] internal partial struct Ftruncate__FILE_END_OF_FILE_INFO {}
    internal partial struct bufToUTF16_sl {}
    [GoBoxViews] internal partial struct canDoSearchSystem32Onceᴛ1 {}
    [GoBoxViews] internal partial struct connectExFuncᴛ1 {}
    internal partial struct getBuf_sl {}
    [GoBoxViews] internal partial struct mountPointReparseBuffer {}
    [GoBoxViews] internal partial struct reparseDataBuffer {}
    [GoBoxViews] internal partial struct sendRecvMsgFuncᴛ1 {}
    [GoBoxViews] internal partial struct symbolicLinkReparseBuffer {}
    internal partial struct sysLinger {}
    internal partial struct utf16ToBuf_sl {}
    internal partial struct win32finddata1 {}
    [GoLocalName("ResourceIDOrString", Stored = typeof(object))] public partial interface ResourceIDOrStringᴅ {}
    public partial interface Sockaddr {}
    public partial struct ACCESS_ALLOWED_ACE {}
    public partial struct ACCESS_MASK {}
    public partial struct ACCESS_MODE {}
    public partial struct ACE_HEADER {}
    public partial struct ACL {}
    public partial struct AFProtocols {}
    [global::go.golib.GoCgoStruct] public partial struct AddrinfoW {}
    public partial struct BIND_OPTS3 {}
    public partial struct BLOB {}
    public partial struct ByHandleFileInformation {}
    public partial struct COAUTHIDENTITY {}
    public partial struct COAUTHINFO {}
    public partial struct CONFIGRET {}
    public partial struct COSERVERINFO {}
    public partial struct CSAddrInfo {}
    public partial struct CURDIR {}
    public partial struct CertBlob {}
    [global::go.golib.GoCgoStruct] public partial struct CertChainContext {}
    public partial struct CertChainElement {}
    public partial struct CertChainFindByIssuerPara {}
    public partial struct CertChainPara {}
    public partial struct CertChainPolicyPara {}
    public partial struct CertChainPolicyStatus {}
    [global::go.golib.GoCgoStruct] public partial struct CertContext {}
    public partial struct CertEnhKeyUsage {}
    [global::go.golib.GoCgoStruct] public partial struct CertExtension {}
    [global::go.golib.GoCgoStruct] public partial struct CertInfo {}
    public partial struct CertNameBlob {}
    public partial struct CertPoliciesInfo {}
    public partial struct CertPolicyInfo {}
    public partial struct CertPolicyQualifierInfo {}
    public partial struct CertPublicKeyInfo {}
    public partial struct CertRdnValueBlob {}
    public partial struct CertRevocationCrlInfo {}
    public partial struct CertRevocationInfo {}
    public partial struct CertSimpleChain {}
    public partial struct CertStrongSignPara {}
    public partial struct CertTrustListInfo {}
    public partial struct CertTrustStatus {}
    public partial struct CertUsageMatch {}
    public partial struct ClassInstallHeader {}
    public partial struct ComStat {}
    public partial struct CommTimeouts {}
    public partial struct ConsoleScreenBufferInfo {}
    public partial struct Coord {}
    public partial struct CrlBlob {}
    public partial struct CryptAlgorithmIdentifier {}
    public partial struct CryptAttrBlob {}
    public partial struct CryptBitBlob {}
    public partial struct CryptDataBlob {}
    public partial struct CryptDerBlob {}
    public partial struct CryptDigestBlob {}
    public partial struct CryptHashBlob {}
    public partial struct CryptIntegerBlob {}
    public partial struct CryptObjidBlob {}
    public partial struct CryptProtectPromptStruct {}
    public partial struct CryptUintBlob {}
    public partial struct DCB {}
    public partial struct DEVINST {}
    public partial struct DEVPROPGUID {}
    public partial struct DEVPROPID {}
    public partial struct DEVPROPKEY {}
    public partial struct DEVPROPTYPE {}
    public partial struct DICD {}
    public partial struct DICS_FLAG {}
    public partial struct DICS_STATE {}
    public partial struct DIGCF {}
    public partial struct DIREG {}
    public partial struct DI_FLAGS {}
    public partial struct DI_FLAGSEX {}
    public partial struct DI_FUNCTION {}
    public partial struct DI_REMOVEDEVICE {}
    public partial struct DLL {}
    public partial struct DLLError {}
    public partial struct DNSMXData {}
    public partial struct DNSPTRData {}
    [GoValueClone("Data")] [global::go.golib.GoCgoStruct] public partial struct DNSRecord {}
    public partial struct DNSSRVData {}
    [GoValueClone("StringArray")] public partial struct DNSTXTData {}
    public partial struct DataBlob {}
    public partial struct DevInfo {}
    public partial struct DevInfoData {}
    [GoBoxViews] public partial struct DevInfoListDetailData {}
    [GoBoxViews] public partial struct DevInstallParams {}
    [GoBoxViews] public partial struct DrvInfoData {}
    [GoBoxViews] public partial struct DrvInfoDetailData {}
    public partial struct ENUM_SERVICE_STATUS {}
    public partial struct ENUM_SERVICE_STATUS_PROCESS {}
    public partial struct EXPLICIT_ACCESS {}
    public partial struct FileNotifyInformation {}
    public partial struct FileZeroDataInformation {}
    public partial struct Filetime {}
    public partial struct GUID {}
    public partial struct GUIThreadInfo {}
    public partial struct HSPFILEQ {}
    public partial struct HWND {}
    public partial struct Handle {}
    public partial struct Hostent {}
    [GoValueClone("Addr")] public partial struct IN6_PKTINFO {}
    [GoValueClone("Addr")] public partial struct IN_PKTINFO {}
    public partial struct IO_COUNTERS {}
    public partial struct IO_STATUS_BLOCK {}
    public partial struct IPMreq {}
    [GoValueClone("Multiaddr")] public partial struct IPv6Mreq {}
    [GoValueClone("Address", "BroadcastAddress", "Netmask")] public partial struct InterfaceInfo {}
    [GoValueClone("PhysicalAddress", "ZoneIndices", "Dhcpv6ClientDuid")] public partial struct IpAdapterAddresses {}
    public partial struct IpAdapterAnycastAddress {}
    [GoValueClone("String")] public partial struct IpAdapterDNSSuffix {}
    public partial struct IpAdapterDnsServerAdapter {}
    public partial struct IpAdapterGatewayAddress {}
    [GoValueClone("AdapterName", "Description", "Address", "IpAddressList", "GatewayList", "DhcpServer", "PrimaryWinsServer", "SecondaryWinsServer")] public partial struct IpAdapterInfo {}
    public partial struct IpAdapterMulticastAddress {}
    public partial struct IpAdapterPrefix {}
    public partial struct IpAdapterUnicastAddress {}
    public partial struct IpAdapterWinsServerAddress {}
    [GoValueClone("IpAddress", "IpMask")] public partial struct IpAddrString {}
    public partial struct IpAddressPrefix {}
    [GoValueClone("String")] public partial struct IpAddressString {}
    [GoValueClone("Value")] public partial struct IpMaskString {}
    public partial struct JOBOBJECT_BASIC_LIMIT_INFORMATION {}
    public partial struct JOBOBJECT_BASIC_UI_RESTRICTIONS {}
    public partial struct JOBOBJECT_EXTENDED_LIMIT_INFORMATION {}
    public partial struct KNOWNFOLDERID {}
    [GoValueClone("reserved1", "reserved2", "reserved3", "reserved4", "reserved5")] public partial struct LDR_DATA_TABLE_ENTRY {}
    public partial struct LIST_ENTRY {}
    public partial struct LUID {}
    public partial struct LUIDAndAttributes {}
    [GoBoxViews] public partial struct LazyDLL {}
    [GoBoxViews] public partial struct LazyProc {}
    public partial struct Linger {}
    public partial struct MULTIPLE_TRUSTEE_OPERATION {}
    public partial struct MemoryBasicInformation {}
    public partial struct MibIfRow {}
    public partial struct MibIfRow2 {}
    [GoValueClone("Table")] public partial struct MibIfTable2 {}
    public partial struct MibIpForwardRow2 {}
    [GoValueClone("Table")] public partial struct MibIpForwardTable2 {}
    public partial struct MibIpInterfaceRow {}
    [GoValueClone("Table")] public partial struct MibIpInterfaceTable {}
    [GoValueClone("Address")] public partial struct MibUnicastIpAddressRow {}
    [GoValueClone("Table")] public partial struct MibUnicastIpAddressTable {}
    public partial struct ModuleEntry32 {}
    public partial struct ModuleInfo {}
    public partial struct NTStatus {}
    public partial struct NTString {}
    public partial struct NTUnicodeString {}
    public partial struct OBJECTS_AND_NAME {}
    public partial struct OBJECTS_AND_SID {}
    public partial struct OBJECT_ATTRIBUTES {}
    public partial struct OsVersionInfoEx {}
    public partial struct Overlapped {}
    [GoValueClone("reserved1", "reserved4", "reserved9", "reserved10", "reserved11", "reserved12")] public partial struct PEB {}
    [GoValueClone("reserved1", "reserved2")] public partial struct PEB_LDR_DATA {}
    public partial struct PROCESS_BASIC_INFORMATION {}
    public partial struct PSAPI_WORKING_SET_EX_BLOCK {}
    public partial struct PSAPI_WORKING_SET_EX_INFORMATION {}
    public partial struct Pointer {}
    public partial struct Proc {}
    public partial struct ProcThreadAttributeList {}
    public partial struct ProcThreadAttributeListContainer {}
    public partial struct ProcessEntry32 {}
    public partial struct ProcessInformation {}
    public partial struct PropChangeParams {}
    public partial struct Protoent {}
    public partial struct QUERY_SERVICE_CONFIG {}
    public partial struct QUERY_SERVICE_LOCK_STATUS {}
    public partial struct RTLP_CURDIR_REF {}
    public partial struct RTL_DRIVE_LETTER_CURDIR {}
    [GoValueClone("Modules")] public partial struct RTL_PROCESS_MODULES {}
    [GoValueClone("FullPathName")] public partial struct RTL_PROCESS_MODULE_INFORMATION {}
    public partial struct RTL_RELATIVE_NAME {}
    [GoValueClone("CurrentDirectories")] public partial struct RTL_USER_PROCESS_PARAMETERS {}
    public partial struct RUNTIME_FUNCTION {}
    public partial struct RawSockaddr {}
    [GoValueClone("Pad")] public partial struct RawSockaddrAny {}
    public partial struct RawSockaddrBth {}
    public partial struct RawSockaddrInet {}
    [GoBoxViews] [GoValueClone("Addr", "Zero")] public partial struct RawSockaddrInet4 {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct RawSockaddrInet6 {}
    [GoBoxViews] [GoValueClone("Path")] public partial struct RawSockaddrUnix {}
    public partial struct Rect {}
    public partial struct RemoveDeviceParams {}
    public partial struct ResourceID {}
    public partial struct Rusage {}
    public partial struct SC_ACTION {}
    [global::go.golib.GoCgoStruct] public partial struct SECURITY_DESCRIPTOR {}
    public partial struct SECURITY_DESCRIPTOR_CONTROL {}
    public partial struct SECURITY_INFORMATION {}
    public partial struct SECURITY_QUALITY_OF_SERVICE {}
    public partial struct SERVICE_DELAYED_AUTO_START_INFO {}
    public partial struct SERVICE_DESCRIPTION {}
    public partial struct SERVICE_FAILURE_ACTIONS {}
    public partial struct SERVICE_FAILURE_ACTIONS_FLAG {}
    public partial struct SERVICE_NOTIFY {}
    public partial struct SERVICE_STATUS {}
    public partial struct SERVICE_STATUS_PROCESS {}
    public partial struct SERVICE_TABLE_ENTRY {}
    public partial struct SE_OBJECT_TYPE {}
    public partial struct SID {}
    public partial struct SIDAndAttributes {}
    public partial struct SPDIT {}
    public partial struct SPDRP {}
    public partial struct SSLExtraCertChainPolicyPara {}
    public partial struct SUOI {}
    public partial struct SYSTEM_PROCESS_INFORMATION {}
    public partial struct SecurityAttributes {}
    public partial struct Servent {}
    public partial struct SidIdentifierAuthority {}
    public partial struct SmallRect {}
    [GoBoxViews] public partial struct SockaddrBth {}
    public partial struct SockaddrGen {}
    [GoBoxViews] [GoValueClone("Addr", "raw")] public partial struct SockaddrInet4 {}
    [GoBoxViews] [GoValueClone("Addr", "raw")] public partial struct SockaddrInet6 {}
    [GoBoxViews] [GoValueClone("raw")] public partial struct SockaddrUnix {}
    public partial struct SocketAddress {}
    public partial struct StartupInfo {}
    public partial struct StartupInfoEx {}
    public partial struct Systemtime {}
    public partial struct TCPKeepalive {}
    public partial struct TRUSTEE {}
    public partial struct TRUSTEE_FORM {}
    public partial struct TRUSTEE_TYPE {}
    public partial struct ThreadEntry32 {}
    public partial struct Timespec {}
    public partial struct Timeval {}
    public partial struct Timezoneinformation {}
    public partial struct Token {}
    [GoValueClone("Groups")] public partial struct Tokengroups {}
    public partial struct Tokenmandatorylabel {}
    public partial struct Tokenprimarygroup {}
    [GoBoxViews] public partial struct Tokenprivileges {}
    public partial struct Tokenuser {}
    public partial struct TransmitFileBuffers {}
    public partial struct TrusteeValue {}
    public partial struct UserInfo10 {}
    public partial struct VS_FIXEDFILEINFO {}
    public partial struct WELL_KNOWN_SID_TYPE {}
    public partial struct WSABuf {}
    public partial struct WSACMSGHDR {}
    [GoValueClone("Description", "SystemStatus")] public partial struct WSAData {}
    public partial struct WSAMsg {}
    public partial struct WSAProtocolChain {}
    public partial struct WSAProtocolInfo {}
    public partial struct WSAQUERYSET {}
    public partial struct WSAVersion {}
    public partial struct WTSSESSION_NOTIFICATION {}
    [global::go.golib.GoCgoStruct] public partial struct WTS_SESSION_INFO {}
    public partial struct WaitStatus {}
    public partial struct Win32FileAttributeData {}
    [GoValueClone("FileName", "AlternateFileName")] public partial struct Win32finddata {}
    public partial struct WinTrustData {}
    public partial struct WinTrustFileInfo {}
    public partial struct WinTrustSignatureSettings {}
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
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(windows_package.CONFIGRET)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛCONFIGRET;
[GoMethodHost(typeof(windows_package.DLL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDLL;
[GoMethodHost(typeof(windows_package.DLLError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDLLError;
[GoMethodHost(typeof(windows_package.DevInfo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDevInfo;
[GoMethodHost(typeof(windows_package.DevInfoListDetailData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDevInfoListDetailData;
[GoMethodHost(typeof(windows_package.DevInstallParams)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDevInstallParams;
[GoMethodHost(typeof(windows_package.DrvInfoData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDrvInfoData;
[GoMethodHost(typeof(windows_package.DrvInfoDetailData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛDrvInfoDetailData;
[GoMethodHost(typeof(windows_package.Filetime)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛFiletime;
[GoMethodHost(typeof(windows_package.GUID)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛGUID;
[GoMethodHost(typeof(windows_package.LazyDLL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛLazyDLL;
[GoMethodHost(typeof(windows_package.LazyProc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛLazyProc;
[GoMethodHost(typeof(windows_package.MibIpForwardTable2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛMibIpForwardTable2;
[GoMethodHost(typeof(windows_package.NTStatus)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛNTStatus;
[GoMethodHost(typeof(windows_package.NTString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛNTString;
[GoMethodHost(typeof(windows_package.NTUnicodeString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛNTUnicodeString;
[GoMethodHost(typeof(windows_package.PSAPI_WORKING_SET_EX_BLOCK)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛPSAPI_WORKING_SET_EX_BLOCK;
[GoMethodHost(typeof(windows_package.Proc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛProc;
[GoMethodHost(typeof(windows_package.ProcThreadAttributeListContainer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛProcThreadAttributeListContainer;
[GoMethodHost(typeof(windows_package.RawSockaddrAny)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛRawSockaddrAny;
[GoMethodHost(typeof(windows_package.SECURITY_DESCRIPTOR)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSECURITY_DESCRIPTOR;
[GoMethodHost(typeof(windows_package.SID)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSID;
[GoMethodHost(typeof(windows_package.SockaddrBth)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSockaddrBth;
[GoMethodHost(typeof(windows_package.SockaddrInet4)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSockaddrInet4;
[GoMethodHost(typeof(windows_package.SockaddrInet6)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSockaddrInet6;
[GoMethodHost(typeof(windows_package.SockaddrUnix)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSockaddrUnix;
[GoMethodHost(typeof(windows_package.SocketAddress)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛSocketAddress;
[GoMethodHost(typeof(windows_package.Timespec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛTimespec;
[GoMethodHost(typeof(windows_package.Timeval)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛTimeval;
[GoMethodHost(typeof(windows_package.Token)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛToken;
[GoMethodHost(typeof(windows_package.Tokengroups)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛTokengroups;
[GoMethodHost(typeof(windows_package.Tokenmandatorylabel)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛTokenmandatorylabel;
[GoMethodHost(typeof(windows_package.Tokenprivileges)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛTokenprivileges;
[GoMethodHost(typeof(windows_package.WaitStatus)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class windowsᴛWaitStatus;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class windowsᴛCONFIGRET {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this CONFIGRET ret) => windows_package.Error⁔(ret);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Errno Win32Error(this CONFIGRET ret, Errno defaultError) => windows_package.Win32Error⁔(ret, defaultError);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Unwrap(this CONFIGRET ret) => windows_package.Unwrap⁔(ret);
}
partial class windowsᴛDLL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Proc> proc, error err) FindProc(this ж<DLL> Ꮡd, @string name) => windows_package.FindProc⁔(Ꮡd, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Proc> MustFindProc(this ж<DLL> Ꮡd, @string name) => windows_package.MustFindProc⁔(Ꮡd, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (ж<Proc> proc, error err) FindProcByOrdinal(this ж<DLL> Ꮡd, uintptr ordinal) => windows_package.FindProcByOrdinal⁔(Ꮡd, ordinal);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Proc> MustFindProcByOrdinal(this ж<DLL> Ꮡd, uintptr ordinal) => windows_package.MustFindProcByOrdinal⁔(Ꮡd, ordinal);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Release(this ref DLL d) => windows_package.Release⁔(ref d);
}
partial class windowsᴛDLLError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref DLLError e) => windows_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Unwrap(this ref DLLError e) => windows_package.Unwrap⁔(ref e);
}
partial class windowsᴛDevInfo {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DevInfoListDetailData>, error) DeviceInfoListDetail(this DevInfo deviceInfoSet) => windows_package.DeviceInfoListDetail⁔(deviceInfoSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DevInfoData>, error) CreateDeviceInfo(this DevInfo deviceInfoSet, @string deviceName, ж<GUID> ᏑclassGUID, @string deviceDescription, uintptr hwndParent, DICD creationFlags) => windows_package.CreateDeviceInfo⁔(deviceInfoSet, deviceName, ᏑclassGUID, deviceDescription, hwndParent, creationFlags);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DevInfoData>, error) EnumDeviceInfo(this DevInfo deviceInfoSet, nint memberIndex) => windows_package.EnumDeviceInfo⁔(deviceInfoSet, memberIndex);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this DevInfo deviceInfoSet) => windows_package.Close⁔(deviceInfoSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error BuildDriverInfoList(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, SPDIT driverType) => windows_package.BuildDriverInfoList⁔(deviceInfoSet, ᏑdeviceInfoData, driverType);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error CancelDriverInfoSearch(this DevInfo deviceInfoSet) => windows_package.CancelDriverInfoSearch⁔(deviceInfoSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DrvInfoData>, error) EnumDriverInfo(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, SPDIT driverType, nint memberIndex) => windows_package.EnumDriverInfo⁔(deviceInfoSet, ᏑdeviceInfoData, driverType, memberIndex);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DrvInfoData>, error) SelectedDriver(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData) => windows_package.SelectedDriver⁔(deviceInfoSet, ᏑdeviceInfoData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetSelectedDriver(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, ж<DrvInfoData> ᏑdriverInfoData) => windows_package.SetSelectedDriver⁔(deviceInfoSet, ᏑdeviceInfoData, ᏑdriverInfoData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DrvInfoDetailData>, error) DriverInfoDetail(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, ж<DrvInfoData> ᏑdriverInfoData) => windows_package.DriverInfoDetail⁔(deviceInfoSet, ᏑdeviceInfoData, ᏑdriverInfoData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error DestroyDriverInfoList(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, SPDIT driverType) => windows_package.DestroyDriverInfoList⁔(deviceInfoSet, ᏑdeviceInfoData, driverType);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error CallClassInstaller(this DevInfo deviceInfoSet, DI_FUNCTION installFunction, ж<DevInfoData> ᏑdeviceInfoData) => windows_package.CallClassInstaller⁔(deviceInfoSet, installFunction, ᏑdeviceInfoData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Handle, error) OpenDevRegKey(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑDeviceInfoData, DICS_FLAG Scope, uint32 HwProfile, DIREG KeyType, uint32 samDesired) => windows_package.OpenDevRegKey⁔(deviceInfoSet, ᏑDeviceInfoData, Scope, HwProfile, KeyType, samDesired);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any, error) DeviceRegistryProperty(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, SPDRP property) => windows_package.DeviceRegistryProperty⁔(deviceInfoSet, ᏑdeviceInfoData, property);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDeviceRegistryProperty(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, SPDRP property, slice<byte> propertyBuffers) => windows_package.SetDeviceRegistryProperty⁔(deviceInfoSet, ᏑdeviceInfoData, property, propertyBuffers);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDeviceRegistryPropertyString(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, SPDRP property, @string str) => windows_package.SetDeviceRegistryPropertyString⁔(deviceInfoSet, ᏑdeviceInfoData, property, str);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DevInstallParams>, error) DeviceInstallParams(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData) => windows_package.DeviceInstallParams⁔(deviceInfoSet, ᏑdeviceInfoData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) DeviceInstanceID(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData) => windows_package.DeviceInstanceID⁔(deviceInfoSet, ᏑdeviceInfoData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error ClassInstallParams(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, ж<ClassInstallHeader> ᏑclassInstallParams, uint32 classInstallParamsSize, ж<uint32> ᏑrequiredSize) => windows_package.ClassInstallParams⁔(deviceInfoSet, ᏑdeviceInfoData, ᏑclassInstallParams, classInstallParamsSize, ᏑrequiredSize);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDeviceInstallParams(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, ж<DevInstallParams> ᏑdeviceInstallParams) => windows_package.SetDeviceInstallParams⁔(deviceInfoSet, ᏑdeviceInfoData, ᏑdeviceInstallParams);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetClassInstallParams(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData, ж<ClassInstallHeader> ᏑclassInstallParams, uint32 classInstallParamsSize) => windows_package.SetClassInstallParams⁔(deviceInfoSet, ᏑdeviceInfoData, ᏑclassInstallParams, classInstallParamsSize);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<DevInfoData>, error) SelectedDevice(this DevInfo deviceInfoSet) => windows_package.SelectedDevice⁔(deviceInfoSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetSelectedDevice(this DevInfo deviceInfoSet, ж<DevInfoData> ᏑdeviceInfoData) => windows_package.SetSelectedDevice⁔(deviceInfoSet, ᏑdeviceInfoData);
}
partial class windowsᴛDevInfoListDetailData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint32 unsafeSizeOf(this ref DevInfoListDetailData _) => windows_package.unsafeSizeOf⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string RemoteMachineName(this ж<DevInfoListDetailData> Ꮡdata) => windows_package.RemoteMachineName⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetRemoteMachineName(this ref DevInfoListDetailData data, @string remoteMachineName) => windows_package.SetRemoteMachineName⁔(ref data, remoteMachineName);
}
partial class windowsᴛDevInstallParams {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string DriverPath(this ж<DevInstallParams> Ꮡparams) => windows_package.DriverPath⁔(Ꮡparams);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDriverPath(this ref DevInstallParams @params, @string driverPath) => windows_package.SetDriverPath⁔(ref @params, driverPath);
}
partial class windowsᴛDrvInfoData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Description(this ж<DrvInfoData> Ꮡdata) => windows_package.Description⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDescription(this ref DrvInfoData data, @string description) => windows_package.SetDescription⁔(ref data, description);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string MfgName(this ж<DrvInfoData> Ꮡdata) => windows_package.MfgName⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetMfgName(this ref DrvInfoData data, @string mfgName) => windows_package.SetMfgName⁔(ref data, mfgName);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ProviderName(this ж<DrvInfoData> Ꮡdata) => windows_package.ProviderName⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetProviderName(this ref DrvInfoData data, @string providerName) => windows_package.SetProviderName⁔(ref data, providerName);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsNewer(this ref DrvInfoData data, Filetime driverDate, uint64 driverVersion) => windows_package.IsNewer⁔(ref data, driverDate, driverVersion);
}
partial class windowsᴛDrvInfoDetailData {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint32 unsafeSizeOf(this ref DrvInfoDetailData _) => windows_package.unsafeSizeOf⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string SectionName(this ж<DrvInfoDetailData> Ꮡdata) => windows_package.SectionName⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string InfFileName(this ж<DrvInfoDetailData> Ꮡdata) => windows_package.InfFileName⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string DrvDescription(this ж<DrvInfoDetailData> Ꮡdata) => windows_package.DrvDescription⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string HardwareID(this ж<DrvInfoDetailData> Ꮡdata) => windows_package.HardwareID⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<@string> CompatIDs(this ж<DrvInfoDetailData> Ꮡdata) => windows_package.CompatIDs⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<uint16> getBuf(this ж<DrvInfoDetailData> Ꮡdata) => windows_package.getBuf⁔(Ꮡdata);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsCompatible(this ж<DrvInfoDetailData> Ꮡdata, @string hwid) => windows_package.IsCompatible⁔(Ꮡdata, hwid);
}
partial class windowsᴛFiletime {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Nanoseconds(this ref Filetime ft) => windows_package.Nanoseconds⁔(ref ft);
}
partial class windowsᴛGUID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this GUID guidʗp) => windows_package.String⁔(guidʗp);
}
partial class windowsᴛLazyDLL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Load(this ж<LazyDLL> Ꮡd) => windows_package.Load⁔(Ꮡd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mustLoad(this ж<LazyDLL> Ꮡd) => windows_package.mustLoad⁔(Ꮡd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Handle(this ж<LazyDLL> Ꮡd) => windows_package.Handle⁔(Ꮡd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<LazyProc> NewProc(this ж<LazyDLL> Ꮡd, @string name) => windows_package.NewProc⁔(Ꮡd, name);
}
partial class windowsᴛLazyProc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Find(this ж<LazyProc> Ꮡp) => windows_package.Find⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void mustFind(this ж<LazyProc> Ꮡp) => windows_package.mustFind⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Addr(this ж<LazyProc> Ꮡp) => windows_package.Addr⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uintptr r1, uintptr r2, error lastErr) Call(this ж<LazyProc> Ꮡp, params ꓸꓸꓸuintptr aʗp) => windows_package.Call⁔(Ꮡp, aʗp);
}
partial class windowsᴛMibIpForwardTable2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<MibIpForwardRow2> Rows(this ref MibIpForwardTable2 t) => windows_package.Rows⁔(ref t);
}
partial class windowsᴛNTStatus {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static syscall.Errno Errno(this NTStatus s) => windows_package.Errno⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this NTStatus s) => windows_package.Error⁔(s);
}
partial class windowsᴛNTString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Slice(this ref NTString s) => windows_package.Slice⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref NTString s) => windows_package.String⁔(ref s);
}
partial class windowsᴛNTUnicodeString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<uint16> Slice(this ref NTUnicodeString s) => windows_package.Slice⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ref NTUnicodeString s) => windows_package.String⁔(ref s);
}
partial class windowsᴛPSAPI_WORKING_SET_EX_BLOCK {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Valid(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.Valid⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 ShareCount(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.ShareCount⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Win32Protection(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.Win32Protection⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Shared(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.Shared⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Node(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.Node⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Locked(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.Locked⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool LargePage(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.LargePage⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Bad(this PSAPI_WORKING_SET_EX_BLOCK b) => windows_package.Bad⁔(b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 intField(this PSAPI_WORKING_SET_EX_BLOCK b, nint start, nint length) => windows_package.intField⁔(b, start, length);
}
partial class windowsᴛProc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Addr(this ref Proc p) => windows_package.Addr⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uintptr r1, uintptr r2, error lastErr) Call(this ref Proc p, params ꓸꓸꓸuintptr aʗp) => windows_package.Call⁔(ref p, aʗp);
}
partial class windowsᴛProcThreadAttributeListContainer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Update(this ref ProcThreadAttributeListContainer al, uintptr attribute, unsafe_package.Pointer value, uintptr size) => windows_package.Update⁔(ref al, attribute, value, size);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Delete(this ref ProcThreadAttributeListContainer al) => windows_package.Delete⁔(ref al);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<ProcThreadAttributeList> List(this ref ProcThreadAttributeListContainer al) => windows_package.List⁔(ref al);
}
partial class windowsᴛRawSockaddrAny {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Sockaddr, error) Sockaddr(this ж<RawSockaddrAny> Ꮡrsa) => windows_package.Sockaddr⁔(Ꮡrsa);
}
partial class windowsᴛSECURITY_DESCRIPTOR {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (SECURITY_DESCRIPTOR_CONTROL control, uint32 revision, error err) Control(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.Control⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetControl(this ж<SECURITY_DESCRIPTOR> Ꮡsd, SECURITY_DESCRIPTOR_CONTROL controlBitsOfInterest, SECURITY_DESCRIPTOR_CONTROL controlBitsToSet) => windows_package.SetControl⁔(Ꮡsd, controlBitsOfInterest, controlBitsToSet);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint8 control, error err) RMControl(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.RMControl⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetRMControl(this ж<SECURITY_DESCRIPTOR> Ꮡsd, uint8 rmControlʗp) => windows_package.SetRMControl⁔(Ꮡsd, rmControlʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<ACL> dacl, bool defaulted, error err) DACL(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.DACL⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetDACL(this ж<SECURITY_DESCRIPTOR> ᏑabsoluteSD, ж<ACL> Ꮡdacl, bool present, bool defaulted) => windows_package.SetDACL⁔(ᏑabsoluteSD, Ꮡdacl, present, defaulted);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<ACL> sacl, bool defaulted, error err) SACL(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.SACL⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetSACL(this ж<SECURITY_DESCRIPTOR> ᏑabsoluteSD, ж<ACL> Ꮡsacl, bool present, bool defaulted) => windows_package.SetSACL⁔(ᏑabsoluteSD, Ꮡsacl, present, defaulted);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<SID> owner, bool defaulted, error err) Owner(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.Owner⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetOwner(this ж<SECURITY_DESCRIPTOR> ᏑabsoluteSD, ж<SID> Ꮡowner, bool defaulted) => windows_package.SetOwner⁔(ᏑabsoluteSD, Ꮡowner, defaulted);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<SID> group, bool defaulted, error err) Group(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.Group⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetGroup(this ж<SECURITY_DESCRIPTOR> ᏑabsoluteSD, ж<SID> Ꮡgroup, bool defaulted) => windows_package.SetGroup⁔(ᏑabsoluteSD, Ꮡgroup, defaulted);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 Length(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.Length⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsValid(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.IsValid⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ж<SECURITY_DESCRIPTOR> Ꮡsd) => windows_package.String⁔(Ꮡsd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<SECURITY_DESCRIPTOR> absoluteSD, error err) ToAbsolute(this ж<SECURITY_DESCRIPTOR> ᏑselfRelativeSD) => windows_package.ToAbsolute⁔(ᏑselfRelativeSD);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<SECURITY_DESCRIPTOR> selfRelativeSD, error err) ToSelfRelative(this ж<SECURITY_DESCRIPTOR> ᏑabsoluteSD) => windows_package.ToSelfRelative⁔(ᏑabsoluteSD);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<SECURITY_DESCRIPTOR> copySelfRelativeSecurityDescriptor(this ж<SECURITY_DESCRIPTOR> ᏑselfRelativeSD) => windows_package.copySelfRelativeSecurityDescriptor⁔(ᏑselfRelativeSD);
}
partial class windowsᴛSID {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ж<SID> Ꮡsid) => windows_package.String⁔(Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Len(this ж<SID> Ꮡsid) => windows_package.Len⁔(Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<SID>, error) Copy(this ж<SID> Ꮡsid) => windows_package.Copy⁔(Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static SidIdentifierAuthority IdentifierAuthority(this ж<SID> Ꮡsid) => windows_package.IdentifierAuthority⁔(Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint8 SubAuthorityCount(this ж<SID> Ꮡsid) => windows_package.SubAuthorityCount⁔(Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 SubAuthority(this ж<SID> Ꮡsid, uint32 idx) => windows_package.SubAuthority⁔(Ꮡsid, idx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsValid(this ж<SID> Ꮡsid) => windows_package.IsValid⁔(Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this ж<SID> Ꮡsid, ж<SID> Ꮡsid2) => windows_package.ΔEquals⁔(Ꮡsid, Ꮡsid2);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsWellKnown(this ж<SID> Ꮡsid, WELL_KNOWN_SID_TYPE sidType) => windows_package.IsWellKnown⁔(Ꮡsid, sidType);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string account, @string domain, uint32 accType, error err) LookupAccount(this ж<SID> Ꮡsid, @string system) => windows_package.LookupAccount⁔(Ꮡsid, system);
}
partial class windowsᴛSockaddrBth {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, int32, error) sockaddr(this ж<SockaddrBth> Ꮡsa) => windows_package.sockaddr⁔(Ꮡsa);
}
partial class windowsᴛSockaddrInet4 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, int32, error) sockaddr(this ж<SockaddrInet4> Ꮡsa) => windows_package.sockaddr⁔(Ꮡsa);
}
partial class windowsᴛSockaddrInet6 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, int32, error) sockaddr(this ж<SockaddrInet6> Ꮡsa) => windows_package.sockaddr⁔(Ꮡsa);
}
partial class windowsᴛSockaddrUnix {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, int32, error) sockaddr(this ж<SockaddrUnix> Ꮡsa) => windows_package.sockaddr⁔(Ꮡsa);
}
partial class windowsᴛSocketAddress {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static net.IP IP(this ref SocketAddress addr) => windows_package.IP⁔(ref addr);
}
partial class windowsᴛTimespec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int64 sec, int64 nsec) Unix(this ref Timespec ts) => windows_package.Unix⁔(ref ts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Nano(this ref Timespec ts) => windows_package.Nano⁔(ref ts);
}
partial class windowsᴛTimeval {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int64 sec, int64 nsec) Unix(this ref Timeval tv) => windows_package.Unix⁔(ref tv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Nano(this ref Timeval tv) => windows_package.Nano⁔(ref tv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Nanoseconds(this ref Timeval tv) => windows_package.Nanoseconds⁔(ref tv);
}
partial class windowsᴛToken {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<@string> env, error err) Environ(this Token token, bool inheritExisting) => windows_package.Environ⁔(token, inheritExisting);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this Token t) => windows_package.Close⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, error) getInfo(this Token t, uint32 @class, nint initSize) => windows_package.getInfo⁔(t, @class, initSize);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Tokenuser>, error) GetTokenUser(this Token t) => windows_package.GetTokenUser⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Tokengroups>, error) GetTokenGroups(this Token t) => windows_package.GetTokenGroups⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ж<Tokenprimarygroup>, error) GetTokenPrimaryGroup(this Token t) => windows_package.GetTokenPrimaryGroup⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) GetUserProfileDirectory(this Token t) => windows_package.GetUserProfileDirectory⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsElevated(this Token token) => windows_package.IsElevated⁔(token);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (Token, error) GetLinkedToken(this Token token) => windows_package.GetLinkedToken⁔(token);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) IsMember(this Token t, ж<SID> Ꮡsid) => windows_package.IsMember⁔(t, Ꮡsid);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool isRestricted, error err) IsRestricted(this Token t) => windows_package.IsRestricted⁔(t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (@string, error) KnownFolderPath(this Token t, ж<KNOWNFOLDERID> ᏑfolderID, uint32 flags) => windows_package.KnownFolderPath⁔(t, ᏑfolderID, flags);
}
partial class windowsᴛTokengroups {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<SIDAndAttributes> AllGroups(this ref Tokengroups g) => windows_package.AllGroups⁔(ref g);
}
partial class windowsᴛTokenmandatorylabel {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 Size(this ref Tokenmandatorylabel tml) => windows_package.Size⁔(ref tml);
}
partial class windowsᴛTokenprivileges {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<LUIDAndAttributes> AllPrivileges(this ж<Tokenprivileges> Ꮡp) => windows_package.AllPrivileges⁔(Ꮡp);
}
partial class windowsᴛWaitStatus {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Exited(this WaitStatus w) => windows_package.Exited⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ExitStatus(this WaitStatus w) => windows_package.ExitStatus⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Signal Signal(this WaitStatus w) => windows_package.Signal⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool CoreDump(this WaitStatus w) => windows_package.CoreDump⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Stopped(this WaitStatus w) => windows_package.Stopped⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Continued(this WaitStatus w) => windows_package.Continued⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Signal StopSignal(this WaitStatus w) => windows_package.StopSignal⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Signaled(this WaitStatus w) => windows_package.Signaled⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint TrapCause(this WaitStatus w) => windows_package.TrapCause⁔(w);
}
// </MethodForwarders>
