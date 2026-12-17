// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using ast = go.go.ast_package;
using syscall = go.syscall_package;
using testing = go.testing_package;
using Δio = go.io_package;
// </ImportedTypeAliases>

using go;
using static go.runtime_package;
using static go.runtime_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("696e746572666163657b537472696e67282920737472696e677d", "TestMapInterfaceKey_GrabBag_i1")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743b206220696e743b206320696e743b206420696e743b206520696e743b206620696e743b206720696e743b206820696e743b206920696e747d", "globstructᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6120696e743b206220696e743b206320696e743b2078205b325d696e747d", "TestTracebackArgs_b")]
[assembly: GoDynamicTypeLift("7374727563747b6c696e654120696e743b206c696e654220696e747d", "compLitᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6d696e20666c6f617436343b206d617820666c6f617436347d", "testsᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b206461746120737472696e677d", "stringdataᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b70205b315d2a696e747d", "BenchmarkMallocTypeInfo8_type")]
[assembly: GoDynamicTypeLift("7374727563747b70205b325d2a696e747d", "BenchmarkMallocTypeInfo16_type")]
[assembly: GoDynamicTypeLift("7374727563747b70205b345d2a696e747d", "BenchmarkMallocTypeInfo32_type")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e4d757465783b2064697220737472696e673b20746172676574206d61705b737472696e675d2a72756e74696d655f746573742e6275696c646578657d", "testprogᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617436343b2079205b343339383436353934313530345d2a627974653b207a205b5d737472696e677d", "TestHugeGCInfo_type")]
[assembly: GoDynamicTypeLift("7374727563747b7820666c6f617436343b2079205b343339383436353934313530345d75696e747074723b207a205b5d737472696e677d", "TestHugeGCInfo_typeᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b7820696e743b2079205b305d696e743b207a205b325d5b305d696e747d", "TestTracebackArgs_x")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(GCCPULimiter))]
[assembly: GoFieldAccess(typeof(GCController))]
[assembly: GoFieldAccess(typeof(RWMutex))]
[assembly: GoFieldAccess(typeof(ScavengeIndex))]
[assembly: GoFieldAccess(typeof(Scavenger))]
[assembly: GoFieldAccess(typeof(TraceMap))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("tracebackx_test.cs", 17, 5, 0)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("runtime/align_runtime_test.go", "align_runtime_test.cs", "AA8eABow")]
[assembly: GoPositionMap("runtime/export_debuglog_test.go", "export_debuglog_test.cs", "ABIigqaCgoKCgoKCgpSCgoKCgpSmgoKCgoKClKaCgoKClII=")]
[assembly: GoPositionMap("runtime/export_test.go", "export_test.cs", "ABwmkpKSkpKSkpLEooKStLSUpJKyoqK0orSUksQACA68ggAJFIKmgpSCpoKCuKKClAAKBoKCgoKCgIKkgpSCgoKmgIIACQqCgoKCgoKCgpSCgoKClIKCgpSClIKCgpSUgoKCpoKCAAgKyoKCgoKCgoKCgoKylIKClJSUgoKCupKSkpKSkrKippSigsyykpTGoqKilILcgraasoKmkqSylJSCgriUpoKCuIKmggAFEIKmgqqCpoK4gpSm7tzKppSUttjSppSUuIKCgoKCgqqCgpSClIKClIKCupKWkoKCgoKUgpSUgoKmgoKClIKUlIKmpoKssoKAkpSCkriCuJSCgoKssqaCgoLugqaCpoKmgqaCpoKCgoKmgqYABkYACgKCgoKClJSCgqaUpoKClAACEoKmgqaitpaSqJIABCSCgqbugoKCptyUgoLKgoK6kqiSgoKUqOwADiKCgoLKgpSCgoKYopSCgpSClIKCgpSUlKiAmKKClIKSgoKClJSClKaClKyygoKClKYAKQyClIKClIKUgqiA7oKUgoKCgoKUgoKUxoKCAAoWgpSCtoKClJSClIK2goKUlIKUtoKCpoKUooKSlJSCgoKUqJKCAAcSkqiSqJKokqiS/gAHIgAJAoKCAAIQAAwMgoKCgpQABhKigoKUqqLu4oKUqJIABywADgKmgoKCppKCgriCpsqCpoKCpoLupoKmypKCgrissqaCyqaCgqb+gtymgoKUAAoWgoKClJSCgpS6ogAHELKmkqaUgoKCgpSC3IKCgoKClMrYlKYADh6CgoKmgpSCyqaipoKmgriCprK4opSkgoLGogAKHpKCgoKCrLKCgoKU3pKCgoKCgpSokoKCgriCgoKCgoIACiLCgoKUgoKUpoKmpIKCgoKUgqaC3KjCAAIS4gAOIsqCgoKmooKClIKCgoKmgqaCpoKmgqaCAAoWgoKCgoKCpoKCgoKmgqaCpoKmgtyigpSokqaCAAIQ0u6CAAkSggAJGMqCgoKmgqaCpoKmgqaCpoKmgqaCpoKmggAPIqKCuIKCgqaCgoKCtIKCgqSCxoKCgpSCpoIAAxQADQyCgoKCgoKUlKiSqJKqwoKCgoKUgoLuggALGIKCgoKCpoKCpoKSpJSmgoKUuIKSpJSmgoKUuKKCgoKUlKaCpoKmgtyCguoABxCCAAQagqaCpoKCgoKClJSmoqakgqaCpqKqos6i7KKWgpSCyoKCuIKCgpSkyKSCAAgQgqaCpoKmlIKCgpSCgqaCgoKCgpSC7oKmgpSCAAgWgqaCtqSU3ILugqaCpoLugu6CpoKmgqaigoKCgoK2gpSCgoKClKaCgoKCgoKClKqigoKCgpSosoKCgoKU", "90-92:1;96-98:1;184-192:1;225-227:1;317-342:1;356-429:1;440-440:1;444-446:2;629-632:1;817-823:1;837-843:1;850-856:1;862-868:1;875-877:1;1036-1040:1;1081-1085:2;1173-1211:1;1320-1325:1;1331-1335:1;1647-1666:1;1850-1856:1;1909-1911:1;2061-2063:1", "2062=runtime.hexdumpMarker.start", "1271=Invoke/1/1/12", "", "543:69,544:9")]
[assembly: GoPositionMap("runtime/export_windows_test.go", "export_windows_test.cs", "AA8ekgADEoI=")]
[assembly: GoPositionMap("runtime/proc_runtime_test.go", "proc_runtime_test.cs", "AAoSgoKCgoKUgoKCgoKCgpSClILcgoKmgoKCgoKU")]
[assembly: GoPositionMap("runtime/symtabinl_test.go", "symtabinl_test.cs", "ABsagoKmgoKCptzugoKCgoAABxCkgoKCgqaUgoKClIKmgoKUgqaClKaClJSC3IKCyoKCypSSlKKClKKCgg==")]
[assembly: GoPositionMap("runtime/tracebackx_test.go", "tracebackx_test.cs", "AAkOyoKSgpQ=", "13-16:1")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.runtime_package;
using static global::go.runtime_internal_test_package;
using ast = global::go.go.ast_package;
using syscall = global::go.syscall_package;
using testing = global::go.testing_package;
using Δio = global::go.io_package;

[GoPackage("runtime")]
public static partial class runtime_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoValueClone("gcControllerState")] partial struct GCController {}
    [GoValueClone("Value")] partial struct PageAlloc {}
    [GoValueClone("Value")] partial struct PallocData {}
    [GoValueClone("semTable")] partial struct SemTable {}
    [GoValueClone("Value")] partial struct TimeHistogram {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸast() => builtin.initPackage(typeof(global::go.go.ast_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸbuild() => builtin.initPackage(typeof(global::go.go.build_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸimporter() => builtin.initPackage(typeof(global::go.go.importer_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸparser() => builtin.initPackage(typeof(global::go.go.parser_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸprinter() => builtin.initPackage(typeof(global::go.go.printer_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtoken() => builtin.initPackage(typeof(global::go.go.token_package));
    [GoInit] internal static void initᴛᴛimportꓸgoꓸtypes() => builtin.initPackage(typeof(global::go.go.types_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸabi() => builtin.initPackage(typeof(@internal.abi_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸprofile() => builtin.initPackage(typeof(@internal.profile_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸgc() => builtin.initPackage(typeof(@internal.runtime.gc_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸmaps() => builtin.initPackage(typeof(@internal.runtime.maps_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸsys() => builtin.initPackage(typeof(@internal.runtime.sys_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸsyscallꓸwindows() => builtin.initPackage(typeof(@internal.runtime.syscall.windows_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸstringslite() => builtin.initPackage(typeof(@internal.stringslite_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsynctest() => builtin.initPackage(typeof(@internal.synctest_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsyscallꓸwindows() => builtin.initPackage(typeof(@internal.syscall.windows_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsyscallꓸwindowsꓸsysdll() => builtin.initPackage(typeof(@internal.syscall.windows.sysdll_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtrace() => builtin.initPackage(typeof(@internal.trace_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtraceꓸtesttrace() => builtin.initPackage(typeof(@internal.trace.testtrace_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbits() => builtin.initPackage(typeof(global::go.math.bits_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸcmplx() => builtin.initPackage(typeof(global::go.math.cmplx_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(global::go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(global::go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(global::go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸmetrics() => builtin.initPackage(typeof(global::go.runtime.metrics_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸpprof() => builtin.initPackage(typeof(global::go.runtime.pprof_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸtrace() => builtin.initPackage(typeof(global::go.runtime.trace_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(global::go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸsyscall() => builtin.initPackage(typeof(syscall_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(unicode.utf8_package));
    [GoInit] internal static void initᴛᴛimportꓸweak() => builtin.initPackage(typeof(weak_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(runtime_internal_test_package.AddrRange)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛAddrRange;
[GoMethodHost(typeof(runtime_internal_test_package.AddrRanges)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛAddrRanges;
[GoMethodHost(typeof(runtime_internal_test_package.BitCursor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛBitCursor;
[GoMethodHost(typeof(runtime_internal_test_package.GCCPULimiter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛGCCPULimiter;
[GoMethodHost(typeof(runtime_internal_test_package.GCController)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛGCController;
[GoMethodHost(typeof(runtime_internal_test_package.ListHead)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛListHead;
[GoMethodHost(typeof(runtime_internal_test_package.ListHeadManual)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛListHeadManual;
[GoMethodHost(typeof(runtime_internal_test_package.LockRank)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛLockRank;
[GoMethodHost(typeof(runtime_internal_test_package.PIController)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛPIController;
[GoMethodHost(typeof(runtime_internal_test_package.PageAlloc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛPageAlloc;
[GoMethodHost(typeof(runtime_internal_test_package.PageCache)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛPageCache;
[GoMethodHost(typeof(runtime_internal_test_package.PallocBits)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛPallocBits;
[GoMethodHost(typeof(runtime_internal_test_package.PallocData)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛPallocData;
[GoMethodHost(typeof(runtime_internal_test_package.PallocSum)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛPallocSum;
[GoMethodHost(typeof(runtime_internal_test_package.ProfBuf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛProfBuf;
[GoMethodHost(typeof(runtime_internal_test_package.RWMutex)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛRWMutex;
[GoMethodHost(typeof(runtime_internal_test_package.ScavengeIndex)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛScavengeIndex;
[GoMethodHost(typeof(runtime_internal_test_package.Scavenger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛScavenger;
[GoMethodHost(typeof(runtime_internal_test_package.SemTable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛSemTable;
[GoMethodHost(typeof(runtime_internal_test_package.StackPoisonCopyRestore)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛStackPoisonCopyRestore;
[GoMethodHost(typeof(runtime_internal_test_package.TimeHistogram)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛTimeHistogram;
[GoMethodHost(typeof(runtime_internal_test_package.TraceMap)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛTraceMap;
[GoMethodHost(typeof(runtime_internal_test_package.TraceStackTable)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛTraceStackTable;
[GoMethodHost(typeof(runtime_internal_test_package.UserArena)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛUserArena;
[GoMethodHost(typeof(global::go.runtime_package.dloggerImpl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_internal_testᴛdloggerImpl;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class runtime_internal_testᴛAddrRange {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Base(this AddrRange a) => runtime_internal_test_package.Base⁔(a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Limit(this AddrRange a) => runtime_internal_test_package.Limit⁔(a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool ΔEquals(this AddrRange a, AddrRange b) => runtime_internal_test_package.ΔEquals⁔(a, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Size(this AddrRange a) => runtime_internal_test_package.Size⁔(a);
}
partial class runtime_internal_testᴛAddrRanges {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<AddrRange> Ranges(this ref AddrRanges a) => runtime_internal_test_package.Ranges⁔(ref a);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nint FindSucc(this ref AddrRanges a, uintptr @base) => runtime_internal_test_package.FindSucc⁔(ref a, @base);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Add(this ж<AddrRanges> Ꮡa, AddrRange r) => runtime_internal_test_package.Add⁔(Ꮡa, r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr TotalBytes(this ref AddrRanges a) => runtime_internal_test_package.TotalBytes⁔(ref a);
}
partial class runtime_internal_testᴛBitCursor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Write(this BitCursor b, ж<byte> Ꮡdata, uintptr cnt) => runtime_internal_test_package.Write⁔(b, Ꮡdata, cnt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static BitCursor Offset(this BitCursor b, uintptr cnt) => runtime_internal_test_package.Offset⁔(b, cnt);
}
partial class runtime_internal_testᴛGCCPULimiter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Fill(this ref GCCPULimiter l) => runtime_internal_test_package.Fill⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Capacity(this ref GCCPULimiter l) => runtime_internal_test_package.Capacity⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Overflow(this ref GCCPULimiter l) => runtime_internal_test_package.Overflow⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Limiting(this ж<GCCPULimiter> Ꮡl) => runtime_internal_test_package.Limiting⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool NeedUpdate(this ж<GCCPULimiter> Ꮡl, int64 now) => runtime_internal_test_package.NeedUpdate⁔(Ꮡl, now);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void StartGCTransition(this ж<GCCPULimiter> Ꮡl, bool enableGC, int64 now) => runtime_internal_test_package.StartGCTransition⁔(Ꮡl, enableGC, now);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FinishGCTransition(this ж<GCCPULimiter> Ꮡl, int64 now) => runtime_internal_test_package.FinishGCTransition⁔(Ꮡl, now);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Update(this ж<GCCPULimiter> Ꮡl, int64 now) => runtime_internal_test_package.Update⁔(Ꮡl, now);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AddAssistTime(this ж<GCCPULimiter> Ꮡl, int64 t) => runtime_internal_test_package.AddAssistTime⁔(Ꮡl, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ResetCapacity(this ж<GCCPULimiter> Ꮡl, int64 now, int32 nprocs) => runtime_internal_test_package.ResetCapacity⁔(Ꮡl, now, nprocs);
}
partial class runtime_internal_testᴛGCController {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void StartCycle(this ж<GCController> Ꮡc, uint64 stackSize, uint64 globalsSize, float64 scannableFrac, nint gomaxprocs) => runtime_internal_test_package.StartCycle⁔(Ꮡc, stackSize, globalsSize, scannableFrac, gomaxprocs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static float64 AssistWorkPerByte(this ж<GCController> Ꮡc) => runtime_internal_test_package.AssistWorkPerByte⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 HeapGoal(this ж<GCController> Ꮡc) => runtime_internal_test_package.HeapGoal⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 HeapLive(this ж<GCController> Ꮡc) => runtime_internal_test_package.HeapLive⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 HeapMarked(this ref GCController c) => runtime_internal_test_package.HeapMarked⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Triggered(this ref GCController c) => runtime_internal_test_package.Triggered⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Revise(this ж<GCController> Ꮡc, GCControllerReviseDelta d) => runtime_internal_test_package.Revise⁔(Ꮡc, d);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void EndCycle(this ж<GCController> Ꮡc, uint64 bytesMarked, int64 assistTime, int64 elapsed, nint gomaxprocs) => runtime_internal_test_package.EndCycle⁔(Ꮡc, bytesMarked, assistTime, elapsed, gomaxprocs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool AddIdleMarkWorker(this ж<GCController> Ꮡc) => runtime_internal_test_package.AddIdleMarkWorker⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool NeedIdleMarkWorker(this ж<GCController> Ꮡc) => runtime_internal_test_package.NeedIdleMarkWorker⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void RemoveIdleMarkWorker(this ж<GCController> Ꮡc) => runtime_internal_test_package.RemoveIdleMarkWorker⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetMaxIdleMarkWorkers(this ж<GCController> Ꮡc, int32 max) => runtime_internal_test_package.SetMaxIdleMarkWorkers⁔(Ꮡc, max);
}
partial class runtime_internal_testᴛListHead {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Init(this ref ListHead head, uintptr off) => runtime_internal_test_package.Init⁔(ref head, off);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Push(this ref ListHead head, unsafe_package.Pointer p) => runtime_internal_test_package.Push⁔(ref head, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static unsafe_package.Pointer Pop(this ref ListHead head) => runtime_internal_test_package.Pop⁔(ref head);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Remove(this ref ListHead head, unsafe_package.Pointer p) => runtime_internal_test_package.Remove⁔(ref head, p);
}
partial class runtime_internal_testᴛListHeadManual {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Init(this ref ListHeadManual head, uintptr off) => runtime_internal_test_package.Init⁔(ref head, off);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Push(this ref ListHeadManual head, unsafe_package.Pointer p) => runtime_internal_test_package.Push⁔(ref head, p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static unsafe_package.Pointer Pop(this ref ListHeadManual head) => runtime_internal_test_package.Pop⁔(ref head);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Remove(this ref ListHeadManual head, unsafe_package.Pointer p) => runtime_internal_test_package.Remove⁔(ref head, p);
}
partial class runtime_internal_testᴛLockRank {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this LockRank l) => runtime_internal_test_package.String⁔(l);
}
partial class runtime_internal_testᴛPIController {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (float64, bool) Next(this ref PIController c, float64 input, float64 setpoint, float64 period) => runtime_internal_test_package.Next⁔(ref c, input, setpoint, period);
}
partial class runtime_internal_testᴛPageAlloc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uintptr, uintptr) Alloc(this ж<PageAlloc> Ꮡp, uintptr npages) => runtime_internal_test_package.Alloc⁔(Ꮡp, npages);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static PageCache AllocToCache(this ж<PageAlloc> Ꮡp) => runtime_internal_test_package.AllocToCache⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Free(this ж<PageAlloc> Ꮡp, uintptr @base, uintptr npages) => runtime_internal_test_package.Free⁔(Ꮡp, @base, npages);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ChunkIdx, ChunkIdx) Bounds(this ж<PageAlloc> Ꮡp) => runtime_internal_test_package.Bounds⁔(Ꮡp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr /*r*/ Scavenge(this ж<PageAlloc> Ꮡp, uintptr nbytes) => runtime_internal_test_package.Scavenge⁔(Ꮡp, nbytes);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static slice<AddrRange> InUse(this ref PageAlloc p) => runtime_internal_test_package.InUse⁔(ref p);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<PallocData> PallocData(this ж<PageAlloc> Ꮡp, ChunkIdx i) => runtime_internal_test_package.PallocData⁔(Ꮡp, i);
}
partial class runtime_internal_testᴛPageCache {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Empty(this ж<PageCache> Ꮡc) => runtime_internal_test_package.Empty⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Base(this ж<PageCache> Ꮡc) => runtime_internal_test_package.Base⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Cache(this ж<PageCache> Ꮡc) => runtime_internal_test_package.Cache⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uint64 Scav(this ж<PageCache> Ꮡc) => runtime_internal_test_package.Scav⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uintptr, uintptr) Alloc(this ж<PageCache> Ꮡc, uintptr npages) => runtime_internal_test_package.Alloc⁔(Ꮡc, npages);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Flush(this ж<PageCache> Ꮡc, ж<PageAlloc> Ꮡs) => runtime_internal_test_package.Flush⁔(Ꮡc, Ꮡs);
}
partial class runtime_internal_testᴛPallocBits {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nuint, nuint) Find(this ж<PallocBits> Ꮡb, uintptr npages, nuint searchIdx) => runtime_internal_test_package.Find⁔(Ꮡb, npages, searchIdx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AllocRange(this ж<PallocBits> Ꮡb, nuint i, nuint n) => runtime_internal_test_package.AllocRange⁔(Ꮡb, i, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Free(this ж<PallocBits> Ꮡb, nuint i, nuint n) => runtime_internal_test_package.Free⁔(Ꮡb, i, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static PallocSum Summarize(this ж<PallocBits> Ꮡb) => runtime_internal_test_package.Summarize⁔(Ꮡb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nuint PopcntRange(this ж<PallocBits> Ꮡb, nuint i, nuint n) => runtime_internal_test_package.PopcntRange⁔(Ꮡb, i, n);
}
partial class runtime_internal_testᴛPallocData {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void allocAll(this ж<PallocData> Ꮡrecvᴛ) => runtime_internal_test_package.allocAll⁔(Ꮡrecvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void allocPages64(this ж<PallocData> Ꮡrecvᴛ, nuint i, uint64 alloc) => runtime_internal_test_package.allocPages64⁔(Ꮡrecvᴛ, i, alloc);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void allocRange(this ж<PallocData> Ꮡrecvᴛ, nuint i, nuint n) => runtime_internal_test_package.allocRange⁔(Ꮡrecvᴛ, i, n);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nuint, nuint) find(this ж<PallocData> Ꮡrecvᴛ, uintptr npages, nuint searchIdx) => runtime_internal_test_package.find⁔(Ꮡrecvᴛ, npages, searchIdx);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nuint find1(this ж<PallocData> Ꮡrecvᴛ, nuint searchIdx) => runtime_internal_test_package.find1⁔(Ꮡrecvᴛ, searchIdx);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nuint, nuint) findLargeN(this ж<PallocData> Ꮡrecvᴛ, uintptr npages, nuint searchIdx) => runtime_internal_test_package.findLargeN⁔(Ꮡrecvᴛ, npages, searchIdx);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nuint, nuint) findSmallN(this ж<PallocData> Ꮡrecvᴛ, uintptr npages, nuint searchIdx) => runtime_internal_test_package.findSmallN⁔(Ꮡrecvᴛ, npages, searchIdx);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void free(this ж<PallocData> Ꮡrecvᴛ, nuint i, nuint n) => runtime_internal_test_package.free⁔(Ꮡrecvᴛ, i, n);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void free1(this ж<PallocData> Ꮡrecvᴛ, nuint i) => runtime_internal_test_package.free1⁔(Ꮡrecvᴛ, i);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void freeAll(this ж<PallocData> Ꮡrecvᴛ) => runtime_internal_test_package.freeAll⁔(Ꮡrecvᴛ);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint64 pages64(this ж<PallocData> Ꮡrecvᴛ, nuint i) => runtime_internal_test_package.pages64⁔(Ꮡrecvᴛ, i);
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static global::go.runtime_package.pallocSum summarize(this ж<PallocData> Ꮡrecvᴛ) => runtime_internal_test_package.summarize⁔(Ꮡrecvᴛ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (nuint, nuint) FindScavengeCandidate(this ж<PallocData> Ꮡd, nuint searchIdx, uintptr min, uintptr max) => runtime_internal_test_package.FindScavengeCandidate⁔(Ꮡd, searchIdx, min, max);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AllocRange(this ж<PallocData> Ꮡd, nuint i, nuint n) => runtime_internal_test_package.AllocRange⁔(Ꮡd, i, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ScavengedSetRange(this ж<PallocData> Ꮡd, nuint i, nuint n) => runtime_internal_test_package.ScavengedSetRange⁔(Ꮡd, i, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<PallocBits> PallocBits(this ж<PallocData> Ꮡd) => runtime_internal_test_package.PallocBits⁔(Ꮡd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<PallocBits> Scavenged(this ж<PallocData> Ꮡd) => runtime_internal_test_package.Scavenged⁔(Ꮡd);
}
partial class runtime_internal_testᴛPallocSum {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nuint Start(this PallocSum m) => runtime_internal_test_package.Start⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nuint Max(this PallocSum m) => runtime_internal_test_package.Max⁔(m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static nuint End(this PallocSum m) => runtime_internal_test_package.End⁔(m);
}
partial class runtime_internal_testᴛProfBuf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Write(this ж<ProfBuf> Ꮡp, ж<unsafe_package.Pointer> Ꮡtag, int64 now, slice<uint64> hdr, slice<uintptr> stk) => runtime_internal_test_package.Write⁔(Ꮡp, Ꮡtag, now, hdr, stk);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<uint64>, slice<unsafe_package.Pointer>, bool) Read(this ж<ProfBuf> Ꮡp, global::go.runtime_package.profBufReadMode mode) => runtime_internal_test_package.Read⁔(Ꮡp, mode);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Close(this ж<ProfBuf> Ꮡp) => runtime_internal_test_package.Close⁔(Ꮡp);
}
partial class runtime_internal_testᴛRWMutex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Init(this ж<RWMutex> Ꮡrw) => runtime_internal_test_package.Init⁔(Ꮡrw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void RLock(this ж<RWMutex> Ꮡrw) => runtime_internal_test_package.RLock⁔(Ꮡrw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void RUnlock(this ж<RWMutex> Ꮡrw) => runtime_internal_test_package.RUnlock⁔(Ꮡrw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Lock(this ж<RWMutex> Ꮡrw) => runtime_internal_test_package.Lock⁔(Ꮡrw);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Unlock(this ж<RWMutex> Ꮡrw) => runtime_internal_test_package.Unlock⁔(Ꮡrw);
}
partial class runtime_internal_testᴛScavengeIndex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (ChunkIdx, nuint) Find(this ж<ScavengeIndex> Ꮡs, bool force) => runtime_internal_test_package.Find⁔(Ꮡs, force);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void AllocRange(this ref ScavengeIndex s, uintptr @base, uintptr limit) => runtime_internal_test_package.AllocRange⁔(ref s, @base, limit);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void FreeRange(this ж<ScavengeIndex> Ꮡs, uintptr @base, uintptr limit) => runtime_internal_test_package.FreeRange⁔(Ꮡs, @base, limit);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void ResetSearchAddrs(this ж<ScavengeIndex> Ꮡs) => runtime_internal_test_package.ResetSearchAddrs⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void NextGen(this ж<ScavengeIndex> Ꮡs) => runtime_internal_test_package.NextGen⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SetEmpty(this ref ScavengeIndex s, ChunkIdx ci) => runtime_internal_test_package.SetEmpty⁔(ref s, ci);
}
partial class runtime_internal_testᴛScavenger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Start(this ж<Scavenger> Ꮡs) => runtime_internal_test_package.Start⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool BlockUntilParked(this ж<Scavenger> Ꮡs, int64 timeout) => runtime_internal_test_package.BlockUntilParked⁔(Ꮡs, timeout);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static uintptr Released(this ж<Scavenger> Ꮡs) => runtime_internal_test_package.Released⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Wake(this ж<Scavenger> Ꮡs) => runtime_internal_test_package.Wake⁔(Ꮡs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Stop(this ж<Scavenger> Ꮡs) => runtime_internal_test_package.Stop⁔(Ꮡs);
}
partial class runtime_internal_testᴛSemTable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Enqueue(this ref SemTable t, ж<uint32> Ꮡaddr) => runtime_internal_test_package.Enqueue⁔(ref t, Ꮡaddr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Dequeue(this ref SemTable t, ж<uint32> Ꮡaddr) => runtime_internal_test_package.Dequeue⁔(ref t, Ꮡaddr);
}
partial class runtime_internal_testᴛStackPoisonCopyRestore {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Restore(this StackPoisonCopyRestore s) => runtime_internal_test_package.Restore⁔(s);
}
partial class runtime_internal_testᴛTimeHistogram {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint64, bool) Count(this ж<TimeHistogram> Ꮡth, nint bucket, nint subBucket) => runtime_internal_test_package.Count⁔(Ꮡth, bucket, subBucket);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Record(this ж<TimeHistogram> Ꮡth, int64 duration) => runtime_internal_test_package.Record⁔(Ꮡth, duration);
}
partial class runtime_internal_testᴛTraceMap {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (uint64, bool) PutString(this ж<TraceMap> Ꮡm, @string s) => runtime_internal_test_package.PutString⁔(Ꮡm, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset(this ж<TraceMap> Ꮡm) => runtime_internal_test_package.Reset⁔(Ꮡm);
}
partial class runtime_internal_testᴛTraceStackTable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Reset(this ж<TraceStackTable> Ꮡt) => runtime_internal_test_package.Reset⁔(Ꮡt);
}
partial class runtime_internal_testᴛUserArena {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Slice(this ref UserArena a, any sl, nint cap) => runtime_internal_test_package.Slice⁔(ref a, sl, cap);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Free(this ref UserArena a) => runtime_internal_test_package.Free⁔(ref a);
}
partial class runtime_internal_testᴛdloggerImpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void End(this ж<global::go.runtime_package.dloggerImpl> Ꮡl) => runtime_internal_test_package.End⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> B(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, bool x) => runtime_internal_test_package.B⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> I(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, nint x) => runtime_internal_test_package.I⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> I16(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, int16 x) => runtime_internal_test_package.I16⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> U64(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, uint64 x) => runtime_internal_test_package.U64⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> Hex(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, uint64 x) => runtime_internal_test_package.Hex⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> P(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, any x) => runtime_internal_test_package.P⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> S(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, @string x) => runtime_internal_test_package.S⁔(Ꮡl, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<global::go.runtime_package.dloggerImpl> PC(this ж<global::go.runtime_package.dloggerImpl> Ꮡl, uintptr x) => runtime_internal_test_package.PC⁔(Ꮡl, x);
}
// </MethodForwarders>
