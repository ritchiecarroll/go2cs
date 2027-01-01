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
using syscall = go.syscall_package;
// </ImportedTypeAliases>

using go;
using static go.golang.org.x.sys.unix_package;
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
[assembly: GoDynamicTypeLift("7374727563747b6e756d2073797363616c6c2e4572726e6f3b206e616d6520737472696e673b206465736320737472696e677d", "errorListᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e756d2073797363616c6c2e5369676e616c3b206e616d6520737472696e673b206465736320737472696e677d", "signalListᴛ1")]
[assembly: GoTypeAlias("Errno", "go.syscall_package.Errno")]
[assembly: GoTypeAlias("Signal", "go.syscall_package.Signal")]
[assembly: GoTypeAlias("SysProcAttr", "go.syscall_package.SysProcAttr")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<SockaddrCtl, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrDatalink, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrInet4, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrInet6, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrUnix, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrVM, Sockaddr>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(26, "815a84a003f5681d")]
[assembly: go.golib.GoInlineArrayType("CtlInfo")]
[assembly: go.golib.GoInlineArrayType("Dirent")]
[assembly: go.golib.GoInlineArrayType("FdSet")]
[assembly: go.golib.GoInlineArrayType("Fsid")]
[assembly: go.golib.GoInlineArrayType("ICMPv6Filter")]
[assembly: go.golib.GoInlineArrayType("IPMreq")]
[assembly: go.golib.GoInlineArrayType("IPMreqn")]
[assembly: go.golib.GoInlineArrayType("IPv6MTUInfo")]
[assembly: go.golib.GoInlineArrayType("IPv6Mreq")]
[assembly: go.golib.GoInlineArrayType("IfreqMTU")]
[assembly: go.golib.GoInlineArrayType("RawSockaddr")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrAny")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrCtl")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrDatalink")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrInet4")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrInet6")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrUnix")]
[assembly: go.golib.GoInlineArrayType("Rusage")]
[assembly: go.golib.GoInlineArrayType("Stat_t")]
[assembly: go.golib.GoInlineArrayType("Statfs_t")]
[assembly: go.golib.GoInlineArrayType("SysvIpcPerm")]
[assembly: go.golib.GoInlineArrayType("SysvShmDesc")]
[assembly: go.golib.GoInlineArrayType("Termios")]
[assembly: go.golib.GoInlineArrayType("Timespec")]
[assembly: go.golib.GoInlineArrayType("Timeval")]
[assembly: go.golib.GoInlineArrayType("Xucred")]
[assembly: go.golib.GoInlineArrays("wide")]
// </InlineArrays>

// <ImplicitConversions>
[assembly: GoImplicitConv<WaitStatus, syscall.Signal>(Inverted = true, ValueType = "uint32")]
[assembly: GoImplicitConv<_C_int, WaitStatus>(Inverted = true, ValueType = "int32")]
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Cmsghdr))]
[assembly: GoFieldAccess(typeof(FdSet))]
[assembly: GoFieldAccess(typeof(IfreqMTU))]
[assembly: GoFieldAccess(typeof(RawSockaddrCtl))]
[assembly: GoFieldAccess(typeof(RawSockaddrDatalink))]
[assembly: GoFieldAccess(typeof(RawSockaddrInet4))]
[assembly: GoFieldAccess(typeof(RawSockaddrInet6))]
[assembly: GoFieldAccess(typeof(RawSockaddrUnix))]
[assembly: GoFieldAccess(typeof(RawSockaddrVM))]
[assembly: GoFieldAccess(typeof(SockaddrCtl))]
[assembly: GoFieldAccess(typeof(SockaddrDatalink))]
[assembly: GoFieldAccess(typeof(SockaddrInet4))]
[assembly: GoFieldAccess(typeof(SockaddrInet6))]
[assembly: GoFieldAccess(typeof(SockaddrUnix))]
[assembly: GoFieldAccess(typeof(SockaddrVM))]
[assembly: GoFieldAccess(typeof(mmapper))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/auxv.go", "auxv.cs", "AAsevIKClIKmgqaCgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/dev_darwin.go", "dev_darwin.cs", "AAgWgqiCqoI=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/dirent.go", "dirent.cs", "AAsegoKUgpSmgpSkgqSCpIKm2IKUpIKkgqSCpgAFEKKCgoKCgpSCgoKCmoKUgoKClIKCgoKogpSCgpQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/env_unix.go", "env_unix.cs", "AAoagqaCpoKmgqaC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/fcntl_darwin.go", "fcntl_darwin.cs", "AAoUgqiCgqiCgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/fdset.go", "fdset.cs", "AAgUgqiCqIKogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/ioctl_unsigned.go", "ioctl_unsigned.cs", "AAoggq6CgqqCgqyGrIQAAhCCgoKmgoKCpoKCgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/mmap_nomremap.go", "mmap_nomremap.cs", "AAkS")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/pagesize_unix.go", "pagesize_unix.cs", "AAoagg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/ptrace_darwin.go", "ptrace_darwin.cs", "AAgSgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/race0.go", "race0.cs", "AAwepqam")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/readdirent_getdirentries.go", "readdirent_getdirentries.cs", "AAoYioI=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/readv_unix.go", "readv_unix.cs", "AAwoooKCgoKUlJS6goKUgoKCgs6CgpSCgoKCpoK4soKCgoKmsoKCgoKmsoKCgpSCgqaygoKClIKC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sockcmsg_unix.go", "sockcmsg_unix.cs", "AAsigqqCpoIABxaCgoKCgoKUgoKUrLKCgpSClKaCgoKUqqKCgoKCgoKClKqigpSClIKCgpQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sockcmsg_unix_other.go", "sockcmsg_unix_other.cs", "AAocgpimuoLIgpaCyrY=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall.go", "syscall.cs", "AAxIgoKUgoKsgoKClKqCgpSsooKUgqiCgqY=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_bsd.go", "syscall_bsd.cs", "AA8ugoKCgpSCgpQAAhSygoKUgqiCpoKCgpSCgpSmgoKmgoKUAAsqlIKClKaUgoKClKaUlJSUgoKUppjCgoKClAACGqKClIKCgoKCgqaigpSCgoKCgoKCpqKCgoKUgoKClKaigpSCgoKCgoKCgqailIKCgoKCgoKCgoKmgoKUnIKChoKmgqaCgoKCgqaCgoKCgoKkpsKCkoKClIqClIKCgpSmsoKSgpiCgpSugoKCgoKUrtKCgoKChIKCgoKUgpSCgpSClIKCqrKCgoKCgoSCgoKCgpSClIKClIKUgpSqgoKClIKUqKSCgqaCpqaCpqKCgpSWgpSmgqaigoKmgoKClIKUpqKCgqaCgoKUgpSmooKCqIKClIKogoKqpoKCgqaCgoKUgpSmgoKCpoKCgpSClKqCgpSClKaCgoKClJSClIKCmLimgoKUgpSqgoKUgpSqgoKU", "", "", "532=TimespecToNsec/1/2/1,NsecToTimeval/1/2/1,TimespecToNsec/2/2/2,NsecToTimeval/2/2/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_darwin.go", "syscall_darwin.cs", "ABAwsoKCgpTOAAAQgoIAAhKCgpSCgoKUlIKCgoKCgpSClIKCgqaCiqiClIKCmIKCpgAULqKCgoKCggAIJKKCgoKUpqKUgoKCgoLGgrikAAQSsgABEoKUgoKCqoKUpoKmgqaCpoKCmKKClIKCgoKUpoKCgoKClKaMgoKUqoKmgqqCqgAANqaCqoKqiKaCqoKqgqaCqoIAAhyaggAHFoKCgoKqgqqCqoKqooKCgIK2goKAgraCgoCCtoKCgIK6goKClMqCgoCCtqbCgpSigoKmgoKCgqaCqoKCgoKmgoKCgqaigoKmgoKClIKUpqKCgqaEgoKUgpSCqIKChJSUgqq8gqqCAAIYsriCgoKUgqaCgoKUgqaC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_darwin_arm64.go", "syscall_darwin_arm64.cs", "AAoWgqaCpqKCgqaCpoKmgqaCpg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_darwin_libSystem.go", "syscall_darwin_libSystem.cs", "AAoYsrKysrKy")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_unix.go", "syscall_unix.cs", "AB1MgpSkpKSkqIKGgpSogoaClKyCgoKCpqiCgoKUAAkYooKogoKoloKCgoKmooKogoKCgoKogpSCpoKmgqaigqaCprKCgoKUgqamsoKUgoKUprKCgoKUgqamsoKUgoKUABtCooKClKaigoKUprKCkoKUpqKCgoKmooKCgqaygoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmooKCgqbCgpKClIKUAAIg4oKCgpSCgpaClKzigoKCgpSmgoKUgpSsooIAAjaigoKClIKCgoKCpqyigoKCgpSmgoKCgoKmpoKmooKCgoKCpqaipoKipqKmgqaCpoKmgqaCgoKUpoKmoqaygpSCprKCgoKClNqUooKClIKUgpSUggACEIIAAhCCgpSClLiogoKCpqiG", "54-56:1;65-67:1;78-83:1", "", "591=TimevalToNsec/1/2/1,NsecToTimespec/1/2/1,TimevalToNsec/2/2/2,NsecToTimespec/2/2/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_unix_gc.go", "syscall_unix_gc.cs", "AAoWsrKy")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sysvshm_unix.go", "sysvshm_unix.cs", "AAoagoKCqJSCiIKogqyCgqaqgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sysvshm_unix_other.go", "sysvshm_unix_other.cs", "AAgWgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/timestruct.go", "timestruct.cs", "AAoYloKCgoKClK6CgoKagpSoloKCgoKCgpSogqiCqIKogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/vgetrandom_unsupported.go", "vgetrandom_unsupported.cs", "AAgSgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zerrors_darwin_arm64.go", "zerrors_darwin_arm64.cs", "AOgN5BsAcuQB")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zsyscall_darwin_arm64.go", "zsyscall_darwin_arm64.cs", "AAkisoKCgpQABBKigoKUAAQSsoKCgpQABBKygoKClAAEEqKCgpQABBKigoKUAAQSsoKCgpQABBKigoKUAAQSooKClAAEEqKCgpQABBKigoKUAAQSooKClAAEEqKCgpQABBKygoKUlIKCgpQABBKigoKUlIKClAAEErKCgoKUAAQSsoKCgpQABBKygoKClAAEEqKCgoKUgoKUAAQSooKClAAEErKCgoKUAAQSooKClJSCgpQABBKigoKUlIKClAAEEqKCgpQABBKigoKUlIKClAAEEqKCgpSUgoKUAAQSooKClJSCgpQABBKigoKUAAQSooKClAAEEqKCggAEEqKCgpQABBKygoKClIKCgpSCgoKUAAQSsoKCgpSCgoKUAAQSooKCgpSCgoKUgoKUAAQSooKCgpSCgpQABBKigoKClIKCgpSCgpQABBKigoKClIKClAAEErKCgoKUgoKClAAEErKCgoKUAAQSooKCgpSCgpQABBKygoKClAAEErKCgoKUqqKCgpQABBKigoKUAAQSooKClKqigoKClIKCgpSCgpQABBKigoKClIKCgpSCgpQABBKigoKUlIKClAAEEqKCgoKUgoKUAAQSooKClAAEEqKCgpSUgoKUAAQSooKClAAEErKCgoKUAAQSsoKCgpQABBKigoKUAAQSsoKCgpQABBKigoKClIKClAAEEqKCgpQABBKigoKClIKClAAEEqKCgoKUgoKUAAQSooKCgpSCgpQABBKigoKClIKClAAEEqKCgoKUgoKUAAQSooKClAAEEqKCgpQABBKigoKClIKCgpSCgpQABBKigoKClIKCgpSCgpQABBKygoKClAAEEqKCgpQABBKigoKClIKCgpSCgpQABBKCggAEEqKCgoKUgoKUAAQSooKClAAEEqKCgpQABBKigoKUAAQSooKCgpSCgpQABBKigoKUAAQSooKCgpSCgpQABBKigoKClIKClAAEEqKCgpQABBKygoKClAAEEqKCgpQABBKigoKUAAQSsoKClJSCgoKUAAQSooKCAAQSooKCAAQSooKCAAQSooKCAAQSsoKCgpQABBKigoIABBKigoIABBKigoIABBKygoKClAAEEqKCgpQABBKigoKUAAQSsoKCgpQABBKigoKUAAQSooKCAAQSooKCAAQSsoKCgpQABBKigoKClIKClAAEEqKCgoKUgoKClIKClAAEEqKCgoKUgoKClIKClAAEEqKCgpQABBKigoKClIKClAAEEqKCgoKUgoKUAAQSooKCgpSCgpQABBKigoKClIKClAAEEqKCgoKUgoKClIKClAAEErKCgoKUgoKClAAEErKCgoKUgoKClAAEErKCgoKUgoKClAAEErKCgpSUgoKClAAEErKCgpSUgoKClAAEErKCgpSUgoKClAAEErKCgoKUgoKUlIKCgpQABBKygoKClIKClJSCgoKUAAQSooKCgpSCgoKUgoKUAAQSooKCgpSCgoKUgoKUAAQSooKCgpSCgpQABBKigoKClIKClAAEErKCgoKUAAQSsoKCgpQABBKigoKClIKClJSCgpQABBKigoKUAAQSooKClAAEEqKCgpQABBKigoKClIKClAAEEqKCgpQABBKigoKUAAQSooKClAAEEqKCgpQABBKigoKUAAQSsoKCgpQABBKigoKUAAQSooKClAAEEqKCgoKUgoKClIKClAAEEqKCgoKUgoKClIKClAAEEqKCgpQABBKigoKClIKClAAEEqKCggAEEqKCgoKUgoKUAAQSooKCgpSCgpQABBKigoKClIKClAAEEqKCgoKUgoKUAAQSsoKClJSCgoKUAAQSsoKCgpQABBKigoKUAAQSsoKClJSCgoKUAAQSsoKClJSCgoKUAAQSsoKClJSCgoKUAAQSsoKClJSCgoKUAAQSooKClAAEEqKCgoKUgoKUAAQSooKClAAEErKCgoKUAAQSooKCgpSCgpQABBKigoKUAAQSooKCgpSCgpQABBKigoKClIKClA==")]
// </GoSourcePositionMaps>

namespace go.golang.org.x.sys;

using static go.golang.org.x.sys.unix_package;
using syscall = go.syscall_package;

[GoPackage("unix", ImportPath = "golang.org/x/sys/unix")]
public static partial class unix_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct _C_int {}
    internal partial struct _C_long {}
    internal partial struct _C_long_long {}
    internal partial struct _C_short {}
    internal partial struct _Gid_t {}
    internal partial struct errorListᴛ1 {}
    [GoBoxViews] internal partial struct mmapper {}
    internal partial struct signalListᴛ1 {}
    public partial interface Sockaddr {}
    public partial struct Attrlist {}
    public partial struct BpfHdr {}
    public partial struct BpfInsn {}
    public partial struct BpfProgram {}
    public partial struct BpfStat {}
    public partial struct BpfVersion {}
    public partial struct Clockinfo {}
    public partial struct Cmsghdr {}
    public partial struct CtlInfo {}
    public partial struct Dirent {}
    [GoValueClone("Pcred", "Ucred", "Vm", "Wmesg", "Login", "Spare")] public partial struct Eproc {}
    [GoValueClone("P_comm")] public partial struct ExternProc {}
    public partial struct Fbootstraptransfer_t {}
    [GoBoxViews] public partial struct FdSet {}
    public partial struct Flock_t {}
    public partial struct Fsid {}
    public partial struct Fstore_t {}
    public partial struct ICMPv6Filter {}
    public partial struct IPMreq {}
    public partial struct IPMreqn {}
    public partial struct IPv6MTUInfo {}
    public partial struct IPv6Mreq {}
    public partial struct IfData {}
    public partial struct IfData64 {}
    public partial struct IfMsghdr {}
    public partial struct IfMsghdr2 {}
    public partial struct IfaMsghdr {}
    public partial struct IfmaMsghdr {}
    public partial struct IfmaMsghdr2 {}
    [GoBoxViews] public partial struct IfreqMTU {}
    [GoValueClone("Spec_dst", "Addr")] public partial struct Inet4Pktinfo {}
    [GoValueClone("Addr")] public partial struct Inet6Pktinfo {}
    public partial struct Iovec {}
    public partial struct Itimerval {}
    public partial struct Kevent_t {}
    [GoValueClone("Proc", "Eproc")] public partial struct KinfoProc {}
    public partial struct Linger {}
    public partial struct Log2phys_t {}
    public partial struct Msghdr {}
    [GoValueClone("Pc_lock")] public partial struct Pcred {}
    public partial struct PollFd {}
    public partial struct Radvisory_t {}
    public partial struct RawSockaddr {}
    public partial struct RawSockaddrAny {}
    public partial struct RawSockaddrCtl {}
    public partial struct RawSockaddrDatalink {}
    [GoBoxViews] public partial struct RawSockaddrInet4 {}
    [GoBoxViews] public partial struct RawSockaddrInet6 {}
    [GoBoxViews] public partial struct RawSockaddrUnix {}
    public partial struct RawSockaddrVM {}
    public partial struct Rlimit {}
    [GoValueClone("Filler")] public partial struct RtMetrics {}
    [GoValueClone("Rmx")] public partial struct RtMsghdr {}
    [GoValueClone("Rmx")] public partial struct RtMsghdr2 {}
    public partial struct Rusage {}
    public partial struct SaEndpoints {}
    public partial struct SaeAssocID {}
    public partial struct SaeConnID {}
    [GoBoxViews] public partial struct SockaddrCtl {}
    [GoBoxViews] [GoValueClone("Data")] public partial struct SockaddrDatalink {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrInet4 {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrInet6 {}
    [GoBoxViews] public partial struct SockaddrUnix {}
    [GoBoxViews] public partial struct SockaddrVM {}
    public partial struct SocketControlMessage {}
    public partial struct Stat_t {}
    public partial struct Statfs_t {}
    public partial struct SysvIpcPerm {}
    public partial struct SysvShmDesc {}
    public partial struct TCPConnectionInfo {}
    public partial struct Termios {}
    public partial struct Timespec {}
    public partial struct Timeval {}
    public partial struct Timeval32 {}
    [GoValueClone("Groups")] public partial struct Ucred {}
    [GoBoxViews] [GoValueClone("Sysname", "Nodename", "Release", "Version", "Machine")] public partial struct Utsname {}
    [GoValueClone("Dummy3", "Dummy4")] public partial struct Vmspace {}
    public partial struct WaitStatus {}
    public partial struct Winsize {}
    public partial struct XSockbuf {}
    public partial struct XSocket {}
    public partial struct XSocket64 {}
    public partial struct XVSockPCB {}
    public partial struct XVSockPgen {}
    public partial struct Xucred {}
    public partial struct _Socklen {}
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
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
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
[GoMethodHost(typeof(unix_package.Cmsghdr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛCmsghdr;
[GoMethodHost(typeof(unix_package.FdSet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛFdSet;
[GoMethodHost(typeof(unix_package.Iovec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛIovec;
[GoMethodHost(typeof(unix_package.Msghdr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛMsghdr;
[GoMethodHost(typeof(unix_package.SockaddrCtl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrCtl;
[GoMethodHost(typeof(unix_package.SockaddrDatalink)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrDatalink;
[GoMethodHost(typeof(unix_package.SockaddrInet4)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrInet4;
[GoMethodHost(typeof(unix_package.SockaddrInet6)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrInet6;
[GoMethodHost(typeof(unix_package.SockaddrUnix)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrUnix;
[GoMethodHost(typeof(unix_package.SockaddrVM)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrVM;
[GoMethodHost(typeof(unix_package.Timespec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTimespec;
[GoMethodHost(typeof(unix_package.Timeval)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTimeval;
[GoMethodHost(typeof(unix_package.WaitStatus)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛWaitStatus;
[GoMethodHost(typeof(unix_package.mmapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛmmapper;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class unixᴛCmsghdr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static unsafe_package.Pointer data(this ж<Cmsghdr> Ꮡh, uintptr offset) => unix_package.data⁔(Ꮡh, offset);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLen(this ref Cmsghdr cmsg, nint length) => unix_package.SetLen⁔(ref cmsg, length);
}
partial class unixᴛFdSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref FdSet fds, nint fd) => unix_package.Set⁔(ref fds, fd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear(this ref FdSet fds, nint fd) => unix_package.Clear⁔(ref fds, fd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSet(this ref FdSet fds, nint fd) => unix_package.IsSet⁔(ref fds, fd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Zero(this ж<FdSet> Ꮡfds) => unix_package.Zero⁔(Ꮡfds);
}
partial class unixᴛIovec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLen(this ref Iovec iov, nint length) => unix_package.SetLen⁔(ref iov, length);
}
partial class unixᴛMsghdr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetControllen(this ref Msghdr msghdr, nint length) => unix_package.SetControllen⁔(ref msghdr, length);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIovlen(this ref Msghdr msghdr, nint length) => unix_package.SetIovlen⁔(ref msghdr, length);
}
partial class unixᴛSockaddrCtl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrCtl> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrDatalink {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrDatalink> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrInet4 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrInet4> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrInet6 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrInet6> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrUnix {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrUnix> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrVM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrVM> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛTimespec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int64 sec, int64 nsec) Unix(this ref Timespec ts) => unix_package.Unix⁔(ref ts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Nano(this ref Timespec ts) => unix_package.Nano⁔(ref ts);
}
partial class unixᴛTimeval {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (int64 sec, int64 nsec) Unix(this ref Timeval tv) => unix_package.Unix⁔(ref tv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int64 Nano(this ref Timeval tv) => unix_package.Nano⁔(ref tv);
}
partial class unixᴛWaitStatus {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Exited(this WaitStatus w) => unix_package.Exited⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ExitStatus(this WaitStatus w) => unix_package.ExitStatus⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Signaled(this WaitStatus w) => unix_package.Signaled⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static syscall.Signal Signal(this WaitStatus w) => unix_package.Signal⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool CoreDump(this WaitStatus w) => unix_package.CoreDump⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Stopped(this WaitStatus w) => unix_package.Stopped⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Killed(this WaitStatus w) => unix_package.Killed⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Continued(this WaitStatus w) => unix_package.Continued⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static syscall.Signal StopSignal(this WaitStatus w) => unix_package.StopSignal⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint TrapCause(this WaitStatus w) => unix_package.TrapCause⁔(w);
}
partial class unixᴛmmapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> data, error err) Mmap(this ж<mmapper> Ꮡm, nint fd, int64 offset, nint length, nint prot, nint flags) => unix_package.Mmap⁔(Ꮡm, fd, offset, length, prot, flags);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Munmap(this ж<mmapper> Ꮡm, slice<byte> data) => unix_package.Munmap⁔(Ꮡm, data);
}
// </MethodForwarders>
