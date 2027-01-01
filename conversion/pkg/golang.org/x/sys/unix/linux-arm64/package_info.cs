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
[assembly: GoImplement<SockaddrALG, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrCAN, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrCANJ1939, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrHCI, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrIUCV, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrInet4, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrInet6, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrL2, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrL2TPIP, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrL2TPIP6, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrLinklayer, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrNFC, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrNFCLLCP, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrNetlink, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrPPPoE, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrRFCOMM, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrTIPC, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrUnix, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrVM, Sockaddr>(Pointer = true)]
[assembly: GoImplement<SockaddrXDP, Sockaddr>(Pointer = true)]
[assembly: GoImplement<TIPCServiceName, TIPCAddr>(Pointer = true)]
[assembly: GoImplement<TIPCServiceRange, TIPCAddr>(Pointer = true)]
[assembly: GoImplement<TIPCSocketAddr, TIPCAddr>(Pointer = true)]
// </InterfaceImplementations>

// The struct types whose arrays this package holds inline (the go.arrays family), as the converter
// admitted them: a `GoInlineArrayType` record per named type, a `GoInlineArrayKeys` record with the
// count and a digest of every admitted type (anonymous ones included), a `GoInlineArrayAnonymous`
// record per admitted anonymous type, a `GoInlineArraySeed` record per -inline-arrays seed, and a
// `GoInlineArrays` record naming the rule when it is not the default. A -tests conversion applies the
// same rule and seeds rather than deciding again, and refuses a production set that admits differently.
// The section exists only while there is a record to hold.
// <InlineArrays>
[assembly: go.golib.GoInlineArrayKeys(59, "acbfc544a4f0e6e6")]
[assembly: go.golib.GoInlineArrayType("EthtoolDrvinfo")]
[assembly: go.golib.GoInlineArrayType("EthtoolTsInfo")]
[assembly: go.golib.GoInlineArrayType("FdSet")]
[assembly: go.golib.GoInlineArrayType("Flock_t")]
[assembly: go.golib.GoInlineArrayType("Fsid")]
[assembly: go.golib.GoInlineArrayType("ICMPv6Filter")]
[assembly: go.golib.GoInlineArrayType("IPMreq")]
[assembly: go.golib.GoInlineArrayType("IPMreqn")]
[assembly: go.golib.GoInlineArrayType("IPv6MTUInfo")]
[assembly: go.golib.GoInlineArrayType("IPv6Mreq")]
[assembly: go.golib.GoInlineArrayType("Inet4Pktinfo")]
[assembly: go.golib.GoInlineArrayType("Inet6Pktinfo")]
[assembly: go.golib.GoInlineArrayType("LoopConfig")]
[assembly: go.golib.GoInlineArrayType("LoopInfo64")]
[assembly: go.golib.GoInlineArrayType("PacketMreq")]
[assembly: go.golib.GoInlineArrayType("PtpClockCaps")]
[assembly: go.golib.GoInlineArrayType("PtpClockTime")]
[assembly: go.golib.GoInlineArrayType("PtpExttsRequest")]
[assembly: go.golib.GoInlineArrayType("PtpPinDesc")]
[assembly: go.golib.GoInlineArrayType("PtpSysOffsetExtended")]
[assembly: go.golib.GoInlineArrayType("PtpSysOffsetPrecise")]
[assembly: go.golib.GoInlineArrayType("PtraceRegs")]
[assembly: go.golib.GoInlineArrayType("PtraceRegsArm")]
[assembly: go.golib.GoInlineArrayType("PtraceRegsArm64")]
[assembly: go.golib.GoInlineArrayType("RawSockaddr")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrALG")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrAny")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrCAN")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrIUCV")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrInet4")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrInet6")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrL2")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrL2TPIP")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrL2TPIP6")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrLinklayer")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrNFCLLCP")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrRFCOMM")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrTIPC")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrUnix")]
[assembly: go.golib.GoInlineArrayType("RawSockaddrVM")]
[assembly: go.golib.GoInlineArrayType("Siginfo")]
[assembly: go.golib.GoInlineArrayType("Sigset_t")]
[assembly: go.golib.GoInlineArrayType("SockaddrStorage")]
[assembly: go.golib.GoInlineArrayType("Stat_t")]
[assembly: go.golib.GoInlineArrayType("Statfs_t")]
[assembly: go.golib.GoInlineArrayType("StatxTimestamp")]
[assembly: go.golib.GoInlineArrayType("Statx_t")]
[assembly: go.golib.GoInlineArrayType("Sysinfo_t")]
[assembly: go.golib.GoInlineArrayType("SysvIpcPerm")]
[assembly: go.golib.GoInlineArrayType("SysvShmDesc")]
[assembly: go.golib.GoInlineArrayType("TCPInfo")]
[assembly: go.golib.GoInlineArrayType("TCPMD5Sig")]
[assembly: go.golib.GoInlineArrayType("Termios")]
[assembly: go.golib.GoInlineArrayType("Timespec")]
[assembly: go.golib.GoInlineArrayType("Timeval")]
[assembly: go.golib.GoInlineArrayType("Timex")]
[assembly: go.golib.GoInlineArrayType("Utsname")]
[assembly: go.golib.GoInlineArrayType("WatchdogInfo")]
[assembly: go.golib.GoInlineArrayType("ifreq")]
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
[assembly: GoFieldAccess(typeof(Ifreq))]
[assembly: GoFieldAccess(typeof(RawFileDedupeRange))]
[assembly: GoFieldAccess(typeof(RawFileDedupeRangeInfo))]
[assembly: GoFieldAccess(typeof(RawSockaddrALG))]
[assembly: GoFieldAccess(typeof(RawSockaddrCAN))]
[assembly: GoFieldAccess(typeof(RawSockaddrIUCV))]
[assembly: GoFieldAccess(typeof(RawSockaddrInet4))]
[assembly: GoFieldAccess(typeof(RawSockaddrInet6))]
[assembly: GoFieldAccess(typeof(RawSockaddrL2))]
[assembly: GoFieldAccess(typeof(RawSockaddrL2TPIP))]
[assembly: GoFieldAccess(typeof(RawSockaddrL2TPIP6))]
[assembly: GoFieldAccess(typeof(RawSockaddrLinklayer))]
[assembly: GoFieldAccess(typeof(RawSockaddrNFC))]
[assembly: GoFieldAccess(typeof(RawSockaddrNFCLLCP))]
[assembly: GoFieldAccess(typeof(RawSockaddrNetlink))]
[assembly: GoFieldAccess(typeof(RawSockaddrRFCOMM))]
[assembly: GoFieldAccess(typeof(RawSockaddrTIPC))]
[assembly: GoFieldAccess(typeof(RawSockaddrUnix))]
[assembly: GoFieldAccess(typeof(RawSockaddrVM))]
[assembly: GoFieldAccess(typeof(RawSockaddrXDP))]
[assembly: GoFieldAccess(typeof(SockaddrALG))]
[assembly: GoFieldAccess(typeof(SockaddrCAN))]
[assembly: GoFieldAccess(typeof(SockaddrCANJ1939))]
[assembly: GoFieldAccess(typeof(SockaddrHCI))]
[assembly: GoFieldAccess(typeof(SockaddrIUCV))]
[assembly: GoFieldAccess(typeof(SockaddrInet4))]
[assembly: GoFieldAccess(typeof(SockaddrInet6))]
[assembly: GoFieldAccess(typeof(SockaddrL2))]
[assembly: GoFieldAccess(typeof(SockaddrL2TPIP))]
[assembly: GoFieldAccess(typeof(SockaddrL2TPIP6))]
[assembly: GoFieldAccess(typeof(SockaddrLinklayer))]
[assembly: GoFieldAccess(typeof(SockaddrNFC))]
[assembly: GoFieldAccess(typeof(SockaddrNFCLLCP))]
[assembly: GoFieldAccess(typeof(SockaddrNetlink))]
[assembly: GoFieldAccess(typeof(SockaddrPPPoE))]
[assembly: GoFieldAccess(typeof(SockaddrRFCOMM))]
[assembly: GoFieldAccess(typeof(SockaddrTIPC))]
[assembly: GoFieldAccess(typeof(SockaddrUnix))]
[assembly: GoFieldAccess(typeof(SockaddrVM))]
[assembly: GoFieldAccess(typeof(SockaddrXDP))]
[assembly: GoFieldAccess(typeof(fileHandle))]
[assembly: GoFieldAccess(typeof(ifreq))]
[assembly: GoFieldAccess(typeof(mremapMmapper))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/affinity_linux.go", "affinity_linux.cs", "ABQ2goKClKqCqoKogqyCpoKmgqaCgriCgoLIgoKCyIKCgqSmgoKClKiCqIKogqiCqoKCgpSogqyCqIKogqiCqIKmgqaCgpQAAhCCqoI=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/auxv.go", "auxv.cs", "AAsevIKClIKmgqaCgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/dev_linux.go", "dev_linux.cs", "AAgqgoKCqIKCgqqCgoKCgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/dirent.go", "dirent.cs", "AAsegoKUgpSmgpSkgqSCpIKm2IKUpIKkgqSCpgAFEKKCgoKCgpSCgoKCmoKUgoKClIKCgoKogpSCgpQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/env_unix.go", "env_unix.cs", "AAoagqaCpoKmgqaC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/fcntl.go", "fcntl.cs", "AA0egoKCgpSogqiCgoKU")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/fdset.go", "fdset.cs", "AAgUgqiCqIKogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/ifreq_linux.go", "ifreq_linux.cs", "AA9IhIKmgpSsggACFIKChKasgoKmgpSCAAQQqIKogoKogqiCgqqCAAgogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/ioctl_linux.go", "ioctl_linux.cs", "AAsYgoKClKaCgoKmgoKCpoKCgqaCpoKCgqaCqoKCgqaClIKqgoKCpoKUgqqCgoKmgpSCqoKCgpSCrJaCgoKqgoKCrIKCgqqCgoKqgqqCqoKsgoKCrISsgqyCABIuooSCgoKCgpSChoKCgoKmloKGgoKCgqamgqaCgoKmgoKCpoKCgqaCgoKqhq6GrIKCgqaqoqiiqoKCgpSqgqiCrII=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/ioctl_unsigned.go", "ioctl_unsigned.cs", "AAoggq6CgqqCgqyGrIQAAhCCgoKmgoKCpoKCgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/mremap.go", "mremap.cs", "ABAgAAgSooKmgoKCgoKUgoKUgoKClIKmgqaigg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/pagesize_unix.go", "pagesize_unix.cs", "AAoagg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/race0.go", "race0.cs", "AAwepqam")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/readdirent_getdents.go", "readdirent_getdents.cs", "AAgUgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/readv_unix.go", "readv_unix.cs", "AAwoooKCgoKUlJS6goKUgoKCgs6CgpSCgoKCpoK4soKCgoKmsoKCgoKmsoKCgpSCgqaygoKClIKC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sockcmsg_linux.go", "sockcmsg_linux.cs", "AAocooKCgoKCgqyigpSClIKUgqiigoKCgoKCqKKCgoKCgoKsopSCgoKCgqaCgoKCgoKm")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sockcmsg_unix.go", "sockcmsg_unix.cs", "AAsigqqCpoIABxaCgoKCgoKUgoKUrLKCgpSClKaCgoKUqqKCgoKCgoKClKqigpSClIKCgpQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sockcmsg_unix_other.go", "sockcmsg_unix_other.cs", "AAocgpimuoLIgpaCyrY=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall.go", "syscall.cs", "AAxIgoKUgoKsgoKClKqCgpSsooKUgqiCgqY=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_linux.go", "syscall_linux.cs", "ABE4gqaCpoKmgqaCgpSsooKUgoKUrIaCgoaCgoKmlKaCAAIkgqaCpoKmgqqCqoKmgqqCgpSCgoKClKqCgpSmgoKCgpSqgqaCpoKqgqaCqoKCgoKUlIKUgoKCgoKUqoKmgoKUgpSmgoKUgpSmhs6igoKCloKagqamsoKClIKogqaCgoKUgoKUpoKCpoKClAAKLJSUlJSUgoKUpoKClKaCgpSmgoKUqsKCgoKUqoKmgqaigpSCgoKCgqaigpSCgoKCgoKmooKCgpiYgpSCgpiChoKEpgAMHKKClIKCgoKCgoIAChiigoKCggAIFqKCgoIAChqigoKCgoKUgoKCggAISqKCgoIACTaigpSCgoKClIKClAAKHqKClIKCgoKUgoKUggAKlAGkgpSCpoKClIKUAAkmooKCgpQAChaigoKCgpQACyaigpSCpgAAEoaCgoKCAA08goKCppSCgoKmlIKCgqaUooKUgoKCggAIFKKCgoIACRaigoKCggAIFKKIgoKClIKUgpSClAAJFKKCgoKCAAwaooKCgoKCgoKUgoK2mKKUgoKCgoKCpoKCgoKCgoKCpoKCjAACEIKClIKmgoKmlIKCgoKkgoKCgoLYgoKmlIKCgoKCpIKCgoKCgtiCyqSCgpaUgtykgrjWgtykgoKUuIKCgqaklLyUtLS0pqSUgpSCgqa4poKCppSUpoKClIKClIKCpKaCgpSCgpTWgoKUlILKpIKClAAHEKTWpsKCkoKClIKCgpSmwoKSgoKUgpSCgoKUprKCkoKUpoKCgoKmgoKCgqaCgoKCAAISgoKCgoIAAhKCgoKCggACEoKCgoKCqoKCgoKCgoKUgqamgoKCgqaCgoKCpoKmgqqCpoKCgpSmgqaCpoKClKaCAAImioKEgoKohKgAAxKCgoKUAAIQgoIAAhCCAAIQggACFIIAAhyCAAIqgoKUrNKCgoKCgoKCgoKWgoKCgqaClIKClIKUgoKmsoKCgoKCgoKCgoKCloKCgoKmgpSCgpSClIKUqIKsrp6CgoKClIKohoKClIKCpqaCpoKmgqaqgoKCgoKUgoKCgpSogoKCgpSCqIKCgoKUgoKCgpSmpoKmgqaCAAQQgoKCgqaCgoKCpoKmsoKCgqaCpoKmlJSUlJiCpoKmgqaCgoKUqqaClIKClAACEoKmgoKUAAI4ggACNqKCgpQAAhCCAAISooKClAACEoKClAACFKKCgpSsooKClAACEoKugq6CrLaCgoKClKaqooKugoKCgpSUgoKUgoKUAAJUtIasgoKClKaCpoKmgqaCpoKmgqyCrIKmgoKmgoKmggACPIKCpoKCprKCgoKCgqaCgqaygoKClIKCggAGLIKCgqaCgqamgoKCpqaCgoKUrIKCAAIUgoIAAxSCpoKCpoKCpoKCgoimpoKElISUpoKClIKClKaClLiCpgALMIKCgoKCgoKmgoKCgoKUqsKGgoKCgoKCgoKElIKClIKUvIKqgoKCgpQABziCAAsmgoKCpq6igoKmqqKElKyCooKmgqKCqqiCgoKqgoKalILcAAIQooKUgqqCgoKUAAIWgqaC", "", "", "924=Uint16/1/1/1;1951=Nanoseconds/1/2/1,NsecToTimeval/1/2/1,Nanoseconds/2/2/2,NsecToTimeval/2/2/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_linux_arm64.go", "syscall_linux_arm64.cs", "AAo6ooKClAACEoKmgqaCroIAAiyCpoKmgoKmuKaigoKClIKUpqKClLimgoKmuKiCgoKUppSUgqaCpoKmgqaCpoKCqoKCiJQ=", "", "", "50=TimevalToNsec/1/2/1,NsecToTimespec/1/2/1,TimevalToNsec/2/2/2,NsecToTimespec/2/2/2;89=TimevalToNsec/1/2/1,NsecToTimespec/1/2/1,TimevalToNsec/2/2/2,NsecToTimespec/2/2/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_linux_gc.go", "syscall_linux_gc.cs", "AAgUyA==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_unix.go", "syscall_unix.cs", "AB1MgpSkpKSkqIKGgpSogoaClKyCgoKCpqiCgoKUAAkYooKogoKoloKCgoKmooKogoKCgoKogpSCpoKmgqaigqaCprKCgoKUgqamsoKUgoKUprKCgoKUgqamsoKUgoKUABtCooKClKaigoKUprKCkoKUpqKCgoKmooKCgqaygoKmgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCpoKCgoKmooKCgqbCgpKClIKUAAIg4oKCgpSCgpaClKzigoKCgpSmgoKUgpSsooIAAjaigoKClIKCgoKCpqyigoKCgpSmgoKCgoKmpoKmooKCgoKCpqaipoKipqKmgqaCpoKmgqaCgoKUpoKmoqaygpSCprKCgoKClNqUooKClIKUgpSUggACEIIAAhCCgpSClLiogoKCpqiG", "54-56:1;65-67:1;78-83:1", "", "591=TimevalToNsec/1/2/1,NsecToTimespec/1/2/1,TimevalToNsec/2/2/2,NsecToTimespec/2/2/2")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/syscall_unix_gc.go", "syscall_unix_gc.cs", "AAoWsrKy")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sysvshm_linux.go", "sysvshm_linux.cs", "AAoagoSm")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/sysvshm_unix.go", "sysvshm_unix.cs", "AAoagoKCqJSCiIKogqyCgqaqgg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/timestruct.go", "timestruct.cs", "AAoYloKCgoKClK6CgoKagpSoloKCgoKCgpSogqiCqIKogg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/vgetrandom_linux.go", "vgetrandom_linux.cs", "AAoa")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zerrors_linux_arm64.go", "zerrors_linux_arm64.cs", "AL0FjgsAjAGYAg==")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zptrace_armnn_linux.go", "zptrace_armnn_linux.cs", "AA0egqiCAAkYgqiC")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zptrace_linux_arm64.go", "zptrace_linux_arm64.cs", "AAYQgoKogoI=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zsyscall_linux.go", "zsyscall_linux.cs", "AAccsoKCgpSqooKCgpSCgpSqooKCgpSCgpSqooKClKqigoKUqqKCgoKUgoKClIKClKqygoKClIKCgpSqsoKCgpSCgoKUqqKCgpSqsoKCgpSqsoKCgpSCgpSUgoKClKqigoKClIKCgpSCgpSqooKCgpSCgpSqooKCgpSCgpSqsoKClJSCgoKUqrKCgoKUqqKCgpSqsoKCgpSqsoKClJSCgoKUqrKCgoKUgoKClKqygoKClIKCgpSCgoKUqqKCgpSUgoKUqrKCgpSUgoKClKqigoKClIKCgpSCgpSqooKClKqigoKUqqKCgpSqooKCgpSCgpSqooKCgpSCgoKUgoKClIKClKqigoKClIKClKqigoKClIKClKqygoKClIKCgpSCgpSUgoKClKqygoKClKqigoKUqqKCgpSqooKCgpSCgpSqooKCgpSCgpSqsoKCgpSqooKClKqigoKUqqKCgpSqooKClKqigoKUqqKCgpSqsoKCgpSqooKCgpSCgpSqsoKCgpSqooKClKqygoKClKqigoKUqrKCgpSUgoKClKqygoKClKqCgqqigoKUqqKCgpSqooKCgpSCgpSqooKClKqygoKClIKClJSCgoKUqqKCgoKUgoKUqrKCgpSUgoKClKqigoKUqqKCgoKUgoKUqqKCgoKUgoKUlIKClKqigoKUqrKCgoKUqrKCgoKUgoKClKqygoKClIKCgpSqooKClKqygoKUlIKCgpSqsoKCgpSqooKCqqKCgqqygoKClKqigoKUqrKCgoKUqqKCgqqygoKClIKCgpSCgpSUgoKClKqigoKUlIKCgpSCgpSqsoKCgpSCgoKUqrKCgoKUqrKCgoKUqqKCgpSqsoKClJSCgoKUqrKCgoKUgoKClIKClJSCgoKUqrKCgpSUgoKClKqygoKClIKClJSCgoKUqrKCgoKUgoKUlIKCgpSqooKCgpSCgoKUgoKUqqKCgoKUgoKClIKClJSCgpSqsoKCgpSCgoKUqqKCgoKUgoKUqqKCgoKUgoKUqqKCgoKUgoKClIKClKqigoKUqrKCgoKUgoKClKqygoKClKqigoKClIKCgpSCgpSqooKClKqigoKUqrKCgoKUqrKCgpSUgoKClKqigoKClIKCgpSCgpSqooKCgpSCgoKUgoKUqrKCgoKUgoKClIKCgpSCgoKUqqKCgpSUgoKUqqKCgpSUgoKUqqKCgpSqsoKCgpSqooKClKqigoKUqqKCgpSqooKCgpSCgoKUgoKUlIKClKqygoKClKqigoKClIKClKqCgqqigoKUqqKCgpSqsoKCgpSqooKClKqigoKUqqKCgpSqsoKCgpSqooKCqqKCgpSqooKCgpSCgpSqooKClKqygoKUlIKCgpSqooKClKqygoKUlIKCgpSqsoKClJSCgoKUqrKCgpSUgoKClKqygoKUlIKCgpSqsoKClJSCgoKUqrKCgpSUgoKClKqigoKUqrKCgoKUqqKCgpSUgoKUqqKCgpSUgoKUqqKCgpSUgoKUqqKCgpSqooKClJSCgpSqooKClJSCgpSqooKClKqigoKClIKClKqigoKClIKClKqigoKClIKClKqygoKClKqygoKUlIKClJSCgoKUqrKCgpSUgoKUlIKCgpSqsoKCgpSqsoKCgpSqooKClKqygoKClKqygoKClKqigoKUqrKCgoKUqqKCgpSqooKClKqigoKUqoKCqoKCqqKCgpSqooKClKqigoKUqqKCgpSUgoKUqqKCgpQ=")]
[assembly: GoPositionMap("golang.org/x/sys@v0.51.0/unix/zsyscall_linux_arm64.go", "zsyscall_linux_arm64.cs", "AAkiooKClKqigoKUqrKCgoKUqqKCgpSqooKClKqigoKUqqKCgoKUgoKUqqKCgpSqooKClKqigoKqooKCqqKCgqqigoKUqqKCgqqigoKUqrKCgoKUqrKCgpSUgoKClKqygoKUlIKCgpSqooKCgpSCgoKUgoKUqrKCgoKUqrKCgoKUqrKCgoKUqrKCgoKUqqKCgpSqsoKCgpSqooKCgpSCgpSqooKClKqigoKClIKClKqygoKClKqigoKUqqKCgpSqsoKCgpSqooKClKqigoKUqqKCgpSqsoKCgpSqooKClKqigoKUqqKCgpSqsoKClJSCgoKUqqKCgpSUgoKUqrKCgoKUqrKCgoKUqrKCgoKUqqKCgpSqooKCgpSCgpQ=")]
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
    [GoBoxViews] internal partial struct fileHandle {}
    [GoBoxViews] internal partial struct ifreq {}
    [GoValueClone("name")] internal partial struct ifreqData {}
    [GoBoxViews] internal partial struct mmapper {}
    [GoBoxViews] internal partial struct mremapMmapper {}
    internal partial struct signalListᴛ1 {}
    internal partial struct sigset_argpack {}
    public partial interface Sockaddr {}
    public partial interface TIPCAddr {}
    public partial struct BlkpgIoctlArg {}
    [GoValueClone("Devname", "Volname")] public partial struct BlkpgPartition {}
    public partial struct CANBitTiming {}
    [GoValueClone("Name")] public partial struct CANBitTimingConst {}
    public partial struct CANBusErrorCounters {}
    public partial struct CANClock {}
    public partial struct CANCtrlMode {}
    public partial struct CANDeviceStats {}
    public partial struct CGroupStats {}
    public partial struct CPUSet {}
    public partial struct CPUSetDynamic {}
    public partial struct CachestatRange {}
    public partial struct Cachestat_t {}
    public partial struct CanFilter {}
    public partial struct CapUserData {}
    public partial struct CapUserHeader {}
    public partial struct Cmsghdr {}
    [GoValueClone("Type", "Geniv")] public partial struct CryptoReportAEAD {}
    [GoValueClone("Type")] public partial struct CryptoReportAKCipher {}
    [GoValueClone("Type")] public partial struct CryptoReportAcomp {}
    [GoValueClone("Type", "Geniv")] public partial struct CryptoReportBlkCipher {}
    [GoValueClone("Type")] public partial struct CryptoReportCipher {}
    [GoValueClone("Type")] public partial struct CryptoReportComp {}
    [GoValueClone("Type")] public partial struct CryptoReportHash {}
    [GoValueClone("Type")] public partial struct CryptoReportKPP {}
    [GoValueClone("Type")] public partial struct CryptoReportLarval {}
    [GoValueClone("Type")] public partial struct CryptoReportRNG {}
    [GoValueClone("Type")] public partial struct CryptoStatAEAD {}
    [GoValueClone("Type")] public partial struct CryptoStatAKCipher {}
    [GoValueClone("Type")] public partial struct CryptoStatCipher {}
    [GoValueClone("Type")] public partial struct CryptoStatCompress {}
    [GoValueClone("Type")] public partial struct CryptoStatHash {}
    [GoValueClone("Type")] public partial struct CryptoStatKPP {}
    [GoValueClone("Type")] public partial struct CryptoStatLarval {}
    [GoValueClone("Type")] public partial struct CryptoStatRNG {}
    [GoValueClone("Name", "Driver_name", "Module_name")] public partial struct CryptoUserAlg {}
    [GoValueClone("Name")] public partial struct Dirent {}
    [GoValueClone("Version", "Name", "Uuid", "Data")] public partial struct DmIoctl {}
    public partial struct DmNameList {}
    public partial struct DmTargetDeps {}
    public partial struct DmTargetMsg {}
    [GoValueClone("Target_type")] public partial struct DmTargetSpec {}
    [GoValueClone("Version")] public partial struct DmTargetVersions {}
    public partial struct EpollEvent {}
    public partial struct EraseInfo {}
    public partial struct EraseInfo64 {}
    public partial struct EthtoolDrvinfo {}
    public partial struct EthtoolTsInfo {}
    public partial struct FanotifyEventMetadata {}
    public partial struct FanotifyResponse {}
    [GoBoxViews] public partial struct FdSet {}
    public partial struct FileCloneRange {}
    public partial struct FileDedupeRange {}
    public partial struct FileDedupeRangeInfo {}
    public partial struct FileHandle {}
    public partial struct Flock_t {}
    [GoValueClone("Key_spec")] public partial struct FscryptAddKeyArg {}
    [GoValueClone("Key_spec")] public partial struct FscryptGetKeyStatusArg {}
    [GoValueClone("Policy")] public partial struct FscryptGetPolicyExArg {}
    [GoValueClone("Raw")] public partial struct FscryptKey {}
    [GoValueClone("U")] public partial struct FscryptKeySpecifier {}
    [GoValueClone("Master_key_descriptor")] public partial struct FscryptPolicy {}
    [GoValueClone("Master_key_descriptor")] public partial struct FscryptPolicyV1 {}
    [GoValueClone("Master_key_identifier")] public partial struct FscryptPolicyV2 {}
    [GoValueClone("Key_spec")] public partial struct FscryptRemoveKeyArg {}
    public partial struct Fsid {}
    public partial struct FsverityDigest {}
    public partial struct FsverityEnableArg {}
    [GoValueClone("Name", "Label")] public partial struct GPIOChipInfo {}
    public partial struct GPIOV2LineAttribute {}
    [GoValueClone("Attrs")] public partial struct GPIOV2LineConfig {}
    public partial struct GPIOV2LineConfigAttribute {}
    public partial struct GPIOV2LineEvent {}
    [GoValueClone("Name", "Consumer", "Attrs")] public partial struct GPIOV2LineInfo {}
    [GoValueClone("Info")] public partial struct GPIOV2LineInfoChanged {}
    [GoValueClone("Offsets", "Consumer", "Config")] public partial struct GPIOV2LineRequest {}
    public partial struct GPIOV2LineValues {}
    public partial struct Genlmsghdr {}
    public partial struct HDDriveCmdHdr {}
    [GoValueClone("Serial_no", "Fw_rev", "Model", "Words69_70", "Words71_74", "Words76_79", "Words104_125", "Words130_155", "Words157_159", "Words161_175", "Words176_205", "Words206_254")] public partial struct HDDriveID {}
    public partial struct HDGeometry {}
    public partial struct HIDRawDevInfo {}
    [GoValueClone("Value")] public partial struct HIDRawReportDescriptor {}
    public partial struct HwTstampConfig {}
    public partial struct ICMPv6Filter {}
    public partial struct IPMIMsg {}
    public partial struct IPMIRecv {}
    public partial struct IPMIReq {}
    public partial struct IPMISystemInterfaceAddr {}
    public partial struct IPMreq {}
    public partial struct IPMreqn {}
    public partial struct IPv6MTUInfo {}
    public partial struct IPv6Mreq {}
    public partial struct IfAddrlblmsg {}
    public partial struct IfAddrmsg {}
    public partial struct IfInfomsg {}
    public partial struct IfaCacheinfo {}
    [GoBoxViews] public partial struct Ifreq {}
    public partial struct Inet4Pktinfo {}
    public partial struct Inet6Pktinfo {}
    public partial struct InotifyEvent {}
    public partial struct Iovec {}
    public partial struct ItimerSpec {}
    public partial struct ItimerWhich {}
    public partial struct Itimerval {}
    public partial struct KCMAttach {}
    public partial struct KCMClone {}
    public partial struct KCMUnattach {}
    public partial struct KernelTimespec {}
    public partial struct KeyctlDHParams {}
    public partial struct LandlockPathBeneathAttr {}
    public partial struct LandlockRulesetAttr {}
    public partial struct Linger {}
    public partial struct LoopConfig {}
    [GoValueClone("Name", "Encrypt_key", "Init", "Reserved")] public partial struct LoopInfo {}
    public partial struct LoopInfo64 {}
    public partial struct Mmsghdr {}
    public partial struct MountAttr {}
    public partial struct Msghdr {}
    public partial struct MtdEccStats {}
    public partial struct MtdInfo {}
    public partial struct MtdOobBuf {}
    public partial struct MtdOobBuf64 {}
    public partial struct MtdWriteReq {}
    [GoValueClone("Eccpos", "Oobfree")] public partial struct NandEcclayout {}
    public partial struct NandOobfree {}
    [GoValueClone("Oobfree", "Eccpos")] public partial struct NandOobinfo {}
    public partial struct NdMsg {}
    public partial struct NdUseroptmsg {}
    public partial struct NexthopGrp {}
    public partial struct Nfgenmsg {}
    public partial struct Nhmsg {}
    public partial struct NlAttr {}
    public partial struct NlMsgerr {}
    public partial struct NlMsghdr {}
    public partial struct NsIdReq {}
    public partial struct OpenHow {}
    public partial struct OtpInfo {}
    public partial struct PPSFData {}
    public partial struct PPSKInfo {}
    public partial struct PPSKParams {}
    public partial struct PPSKTime {}
    public partial struct PacketMreq {}
    public partial struct PerfEventAttr {}
    public partial struct PerfEventMmapPage {}
    public partial struct PidfdInfo {}
    public partial struct PollFd {}
    public partial struct PrefixCacheinfo {}
    public partial struct Prefixmsg {}
    public partial struct PtpClockCaps {}
    public partial struct PtpClockTime {}
    [GoValueClone("Rsv")] public partial struct PtpExttsEvent {}
    public partial struct PtpExttsRequest {}
    public partial struct PtpPeroutRequest {}
    public partial struct PtpPinDesc {}
    [GoValueClone("Rsv", "Ts")] public partial struct PtpSysOffset {}
    public partial struct PtpSysOffsetExtended {}
    public partial struct PtpSysOffsetPrecise {}
    public partial struct PtraceRegs {}
    public partial struct PtraceRegsArm {}
    public partial struct PtraceRegsArm64 {}
    public partial struct RTCPLLInfo {}
    public partial struct RTCTime {}
    public partial struct RTCWkAlrm {}
    public partial struct RawFileDedupeRange {}
    public partial struct RawFileDedupeRangeInfo {}
    public partial struct RawSockaddr {}
    [GoBoxViews] public partial struct RawSockaddrALG {}
    public partial struct RawSockaddrAny {}
    public partial struct RawSockaddrCAN {}
    public partial struct RawSockaddrHCI {}
    public partial struct RawSockaddrIUCV {}
    [GoBoxViews] public partial struct RawSockaddrInet4 {}
    [GoBoxViews] public partial struct RawSockaddrInet6 {}
    [GoBoxViews] public partial struct RawSockaddrL2 {}
    public partial struct RawSockaddrL2TPIP {}
    public partial struct RawSockaddrL2TPIP6 {}
    public partial struct RawSockaddrLinklayer {}
    public partial struct RawSockaddrNFC {}
    [GoBoxViews] public partial struct RawSockaddrNFCLLCP {}
    public partial struct RawSockaddrNetlink {}
    public partial struct RawSockaddrPPPoX {}
    public partial struct RawSockaddrRFCOMM {}
    [GoBoxViews] public partial struct RawSockaddrTIPC {}
    [GoBoxViews] public partial struct RawSockaddrUnix {}
    public partial struct RawSockaddrVM {}
    public partial struct RawSockaddrXDP {}
    public partial struct RegionInfo {}
    public partial struct RemoteIovec {}
    public partial struct Rlimit {}
    public partial struct RtAttr {}
    public partial struct RtGenmsg {}
    public partial struct RtMsg {}
    public partial struct RtNexthop {}
    public partial struct Rusage {}
    public partial struct SchedAttr {}
    [GoValueClone("Ts")] public partial struct ScmTimestamping {}
    public partial struct Siginfo {}
    public partial struct SignalfdSiginfo {}
    public partial struct Sigset_t {}
    public partial struct SockDiagReq {}
    public partial struct SockExtendedErr {}
    public partial struct SockFilter {}
    public partial struct SockFprog {}
    [GoBoxViews] public partial struct SockaddrALG {}
    [GoBoxViews] public partial struct SockaddrCAN {}
    [GoBoxViews] public partial struct SockaddrCANJ1939 {}
    [GoBoxViews] public partial struct SockaddrHCI {}
    [GoBoxViews] public partial struct SockaddrIUCV {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrInet4 {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrInet6 {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrL2 {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrL2TPIP {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrL2TPIP6 {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrLinklayer {}
    [GoBoxViews] public partial struct SockaddrNFC {}
    [GoBoxViews] public partial struct SockaddrNFCLLCP {}
    [GoBoxViews] public partial struct SockaddrNetlink {}
    [GoBoxViews] [GoValueClone("raw")] public partial struct SockaddrPPPoE {}
    [GoBoxViews] [GoValueClone("Addr")] public partial struct SockaddrRFCOMM {}
    public partial struct SockaddrStorage {}
    [GoBoxViews] public partial struct SockaddrTIPC {}
    [GoBoxViews] public partial struct SockaddrUnix {}
    [GoBoxViews] public partial struct SockaddrVM {}
    [GoBoxViews] public partial struct SockaddrXDP {}
    public partial struct SocketControlMessage {}
    public partial struct Stat_t {}
    public partial struct Statfs_t {}
    public partial struct StatxTimestamp {}
    public partial struct Statx_t {}
    public partial struct Sysinfo_t {}
    public partial struct SysvIpcPerm {}
    public partial struct SysvShmDesc {}
    public partial struct TCPBBRInfo {}
    public partial struct TCPDCTCPInfo {}
    public partial struct TCPInfo {}
    public partial struct TCPMD5Sig {}
    public partial struct TCPRepairOpt {}
    public partial struct TCPVegasInfo {}
    [GoValueClone("S")] public partial struct TIPCEvent {}
    public partial struct TIPCGroupReq {}
    [GoValueClone("Linkname")] public partial struct TIPCSIOCLNReq {}
    [GoValueClone("Id")] public partial struct TIPCSIOCNodeIDReq {}
    public partial struct TIPCServiceName {}
    public partial struct TIPCServiceRange {}
    public partial struct TIPCSocketAddr {}
    [GoValueClone("Handle")] public partial struct TIPCSubscr {}
    [GoValueClone("Ac_comm", "Ac_pad")] public partial struct Taskstats {}
    public partial struct Termios {}
    public partial struct Time_t {}
    public partial struct Timespec {}
    public partial struct Timeval {}
    public partial struct Timex {}
    public partial struct Tms {}
    public partial struct Tpacket2Hdr {}
    public partial struct Tpacket3Hdr {}
    public partial struct TpacketAuxdata {}
    public partial struct TpacketBDTS {}
    [GoValueClone("Hdr")] public partial struct TpacketBlockDesc {}
    public partial struct TpacketHdr {}
    public partial struct TpacketHdrV1 {}
    public partial struct TpacketHdrVariant1 {}
    public partial struct TpacketReq {}
    public partial struct TpacketReq3 {}
    public partial struct TpacketStats {}
    public partial struct TpacketStatsV3 {}
    public partial struct Ucred {}
    [GoValueClone("Fname", "Fpack")] public partial struct Ustat_t {}
    public partial struct Utimbuf {}
    public partial struct Utsname {}
    public partial struct WaitStatus {}
    public partial struct WatchdogInfo {}
    public partial struct Winsize {}
    public partial struct XDPDesc {}
    public partial struct XDPMmapOffsets {}
    public partial struct XDPRingOffset {}
    public partial struct XDPStatistics {}
    public partial struct XDPUmemReg {}
    public partial struct _Socklen {}
    public partial struct cpuMask {}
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
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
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
[GoMethodHost(typeof(unix_package.CPUSet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛCPUSet;
[GoMethodHost(typeof(unix_package.CPUSetDynamic)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛCPUSetDynamic;
[GoMethodHost(typeof(unix_package.Cmsghdr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛCmsghdr;
[GoMethodHost(typeof(unix_package.FdSet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛFdSet;
[GoMethodHost(typeof(unix_package.FileHandle)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛFileHandle;
[GoMethodHost(typeof(unix_package.Ifreq)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛIfreq;
[GoMethodHost(typeof(unix_package.Iovec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛIovec;
[GoMethodHost(typeof(unix_package.Msghdr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛMsghdr;
[GoMethodHost(typeof(unix_package.PtraceRegs)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛPtraceRegs;
[GoMethodHost(typeof(unix_package.RawSockaddrNFCLLCP)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛRawSockaddrNFCLLCP;
[GoMethodHost(typeof(unix_package.SockaddrALG)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrALG;
[GoMethodHost(typeof(unix_package.SockaddrCAN)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrCAN;
[GoMethodHost(typeof(unix_package.SockaddrCANJ1939)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrCANJ1939;
[GoMethodHost(typeof(unix_package.SockaddrHCI)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrHCI;
[GoMethodHost(typeof(unix_package.SockaddrIUCV)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrIUCV;
[GoMethodHost(typeof(unix_package.SockaddrInet4)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrInet4;
[GoMethodHost(typeof(unix_package.SockaddrInet6)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrInet6;
[GoMethodHost(typeof(unix_package.SockaddrL2)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrL2;
[GoMethodHost(typeof(unix_package.SockaddrL2TPIP)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrL2TPIP;
[GoMethodHost(typeof(unix_package.SockaddrL2TPIP6)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrL2TPIP6;
[GoMethodHost(typeof(unix_package.SockaddrLinklayer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrLinklayer;
[GoMethodHost(typeof(unix_package.SockaddrNFC)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrNFC;
[GoMethodHost(typeof(unix_package.SockaddrNFCLLCP)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrNFCLLCP;
[GoMethodHost(typeof(unix_package.SockaddrNetlink)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrNetlink;
[GoMethodHost(typeof(unix_package.SockaddrPPPoE)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrPPPoE;
[GoMethodHost(typeof(unix_package.SockaddrRFCOMM)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrRFCOMM;
[GoMethodHost(typeof(unix_package.SockaddrTIPC)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrTIPC;
[GoMethodHost(typeof(unix_package.SockaddrUnix)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrUnix;
[GoMethodHost(typeof(unix_package.SockaddrVM)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrVM;
[GoMethodHost(typeof(unix_package.SockaddrXDP)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛSockaddrXDP;
[GoMethodHost(typeof(unix_package.TIPCServiceName)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTIPCServiceName;
[GoMethodHost(typeof(unix_package.TIPCServiceRange)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTIPCServiceRange;
[GoMethodHost(typeof(unix_package.TIPCSocketAddr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTIPCSocketAddr;
[GoMethodHost(typeof(unix_package.Timespec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTimespec;
[GoMethodHost(typeof(unix_package.Timeval)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛTimeval;
[GoMethodHost(typeof(unix_package.WaitStatus)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛWaitStatus;
[GoMethodHost(typeof(unix_package.mmapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛmmapper;
[GoMethodHost(typeof(unix_package.mremapMmapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class unixᴛmremapMmapper;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class unixᴛCPUSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Zero(this ref CPUSet s) => unix_package.Zero⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fill(this ref CPUSet s) => unix_package.Fill⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this ref CPUSet s, nint cpu) => unix_package.Set⁔(ref s, cpu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear(this ref CPUSet s, nint cpu) => unix_package.Clear⁔(ref s, cpu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSet(this ref CPUSet s, nint cpu) => unix_package.IsSet⁔(ref s, cpu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this ref CPUSet s) => unix_package.Count⁔(ref s);
}
partial class unixᴛCPUSetDynamic {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Zero(this CPUSetDynamic s) => unix_package.Zero⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Fill(this CPUSetDynamic s) => unix_package.Fill⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Set(this CPUSetDynamic s, nint cpu) => unix_package.Set⁔(s, cpu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear(this CPUSetDynamic s, nint cpu) => unix_package.Clear⁔(s, cpu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool IsSet(this CPUSetDynamic s, nint cpu) => unix_package.IsSet⁔(s, cpu);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Count(this CPUSetDynamic s) => unix_package.Count⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uintptr size(this CPUSetDynamic s) => unix_package.size⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static unsafe_package.Pointer pointer(this CPUSetDynamic s) => unix_package.pointer⁔(s);
}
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
partial class unixᴛFileHandle {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint Size(this ref FileHandle fh) => unix_package.Size⁔(ref fh);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static int32 Type(this ref FileHandle fh) => unix_package.Type⁔(ref fh);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<byte> Bytes(this ref FileHandle fh) => unix_package.Bytes⁔(ref fh);
}
partial class unixᴛIfreq {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Name(this ж<Ifreq> Ꮡifr) => unix_package.Name⁔(Ꮡifr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (slice<byte>, error) Inet4Addr(this ж<Ifreq> Ꮡifr) => unix_package.Inet4Addr⁔(Ꮡifr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error SetInet4Addr(this ж<Ifreq> Ꮡifr, slice<byte> v) => unix_package.SetInet4Addr⁔(Ꮡifr, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint16 Uint16(this ж<Ifreq> Ꮡifr) => unix_package.Uint16⁔(Ꮡifr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetUint16(this ж<Ifreq> Ꮡifr, uint16 v) => unix_package.SetUint16⁔(Ꮡifr, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint32 Uint32(this ж<Ifreq> Ꮡifr) => unix_package.Uint32⁔(Ꮡifr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetUint32(this ж<Ifreq> Ꮡifr, uint32 v) => unix_package.SetUint32⁔(Ꮡifr, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ж<Ifreq> Ꮡifr) => unix_package.clear⁔(Ꮡifr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ifreqData withData(this Ifreq ifr, unsafe_package.Pointer p) => unix_package.withData⁔(ifr, p);
}
partial class unixᴛIovec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetLen(this ref Iovec iov, nint length) => unix_package.SetLen⁔(ref iov, length);
}
partial class unixᴛMsghdr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetControllen(this ref Msghdr msghdr, nint length) => unix_package.SetControllen⁔(ref msghdr, length);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetIovlen(this ref Msghdr msghdr, nint length) => unix_package.SetIovlen⁔(ref msghdr, length);
}
partial class unixᴛPtraceRegs {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 PC(this ref PtraceRegs r) => unix_package.PC⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetPC(this ref PtraceRegs r, uint64 pc) => unix_package.SetPC⁔(ref r, pc);
}
partial class unixᴛRawSockaddrNFCLLCP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetServiceNameLen(this ref RawSockaddrNFCLLCP rsa, nint length) => unix_package.SetServiceNameLen⁔(ref rsa, length);
}
partial class unixᴛSockaddrALG {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrALG> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrCAN {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrCAN> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrCANJ1939 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrCANJ1939> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrHCI {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrHCI> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrIUCV {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrIUCV> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrInet4 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrInet4> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrInet6 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrInet6> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrL2 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrL2> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrL2TPIP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrL2TPIP> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrL2TPIP6 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrL2TPIP6> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrLinklayer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrLinklayer> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrNFC {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrNFC> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrNFCLLCP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrNFCLLCP> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrNetlink {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrNetlink> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrPPPoE {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrPPPoE> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrRFCOMM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrRFCOMM> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrTIPC {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrTIPC> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrUnix {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrUnix> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrVM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrVM> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛSockaddrXDP {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (unsafe_package.Pointer, _Socklen, error) sockaddr(this ж<SockaddrXDP> Ꮡsa) => unix_package.sockaddr⁔(Ꮡsa);
}
partial class unixᴛTIPCServiceName {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[12]*/ array<byte> tipcAddr(this ж<TIPCServiceName> Ꮡsa) => unix_package.tipcAddr⁔(Ꮡsa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint8 tipcAddrtype(this ref TIPCServiceName sa) => unix_package.tipcAddrtype⁔(ref sa);
}
partial class unixᴛTIPCServiceRange {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[12]*/ array<byte> tipcAddr(this ж<TIPCServiceRange> Ꮡsa) => unix_package.tipcAddr⁔(Ꮡsa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint8 tipcAddrtype(this ref TIPCServiceRange sa) => unix_package.tipcAddrtype⁔(ref sa);
}
partial class unixᴛTIPCSocketAddr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static /*[12]*/ array<byte> tipcAddr(this ж<TIPCSocketAddr> Ꮡsa) => unix_package.tipcAddr⁔(Ꮡsa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint8 tipcAddrtype(this ref TIPCSocketAddr sa) => unix_package.tipcAddrtype⁔(ref sa);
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
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Signaled(this WaitStatus w) => unix_package.Signaled⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Stopped(this WaitStatus w) => unix_package.Stopped⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Continued(this WaitStatus w) => unix_package.Continued⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool CoreDump(this WaitStatus w) => unix_package.CoreDump⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint ExitStatus(this WaitStatus w) => unix_package.ExitStatus⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static syscall.Signal Signal(this WaitStatus w) => unix_package.Signal⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static syscall.Signal StopSignal(this WaitStatus w) => unix_package.StopSignal⁔(w);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint TrapCause(this WaitStatus w) => unix_package.TrapCause⁔(w);
}
partial class unixᴛmmapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> data, error err) Mmap(this ж<mmapper> Ꮡm, nint fd, int64 offset, nint length, nint prot, nint flags) => unix_package.Mmap⁔(Ꮡm, fd, offset, length, prot, flags);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Munmap(this ж<mmapper> Ꮡm, slice<byte> data) => unix_package.Munmap⁔(Ꮡm, data);
}
partial class unixᴛmremapMmapper {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> data, error err) Mremap(this ж<mremapMmapper> Ꮡm, slice<byte> oldData, nint newLength, nint flags) => unix_package.Mremap⁔(Ꮡm, oldData, newLength, flags);
}
// </MethodForwarders>
