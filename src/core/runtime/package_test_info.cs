// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.runtime_package;
global using static global::go.runtime_internal_test_package;

// <ImportedTypeAliases>
global using windowsꓸContext = go.@internal.runtime.syscall.windows_package.Context;
using ast = go.go.ast_package;
using syscall = go.syscall_package;
using testing = go.testing_package;
using Δio = go.io_package;
// </ImportedTypeAliases>

using go;
using static global::go.runtime_test_package;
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
[assembly: GoTypeAlias("CPUStats", "global::go.runtime_package.cpuStats")]
[assembly: GoTypeAlias("Dlogger", "global::go.runtime_package.dloggerImpl")]
[assembly: GoTypeAlias("G", "global::go.runtime_package.g")]
[assembly: GoTypeAlias("Mutex", "global::go.runtime_package.mutex")]
[assembly: GoTypeAlias("Sudog", "global::go.runtime_package.sudog")]
[assembly: GoTypeAlias("TimeTimer", "global::go.runtime_package.timeTimer")]
[assembly: GoTypeAlias("XRegPerG", "global::go.runtime_package.xRegPerG")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<BytesKey, Key>(Pointer = true)]
[assembly: GoImplement<EfaceKey, Key>(Pointer = true)]
[assembly: GoImplement<I2, I1>]
[assembly: GoImplement<IfaceImpl, Iface>]
[assembly: GoImplement<IfaceKey, Key>(Pointer = true)]
[assembly: GoImplement<Int32Key, Key>(Pointer = true)]
[assembly: GoImplement<Int64Key, Key>(Pointer = true)]
[assembly: GoImplement<T16, I1>]
[assembly: GoImplement<T32, I1>]
[assembly: GoImplement<T64, I1>]
[assembly: GoImplement<T8, I1>]
[assembly: GoImplement<TL, I1>]
[assembly: GoImplement<TM, I1>]
[assembly: GoImplement<TM, I2>]
[assembly: GoImplement<TS, I1>]
[assembly: GoImplement<Tslice, I1>]
[assembly: GoImplement<Tstr, I1>]
[assembly: GoImplement<Visitor, go.go.ast_package.Visitor>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<canString, TestMapInterfaceKey_GrabBag_i1>]
[assembly: GoImplement<fInter, ifaceHash_i>]
[assembly: GoImplement<go.runtime_test_package.mutex, locker2>(Pointer = true)]
[assembly: GoImplement<myError, error>]
[assembly: GoImplement<panicStructKey, TestMapInterfaceKey_GrabBag_i1>]
[assembly: GoImplement<rwmutexReadWrite, locker2>(Pointer = true)]
[assembly: GoImplement<rwmutexWrite, locker2>(Pointer = true)]
[assembly: GoImplement<rwmutexWriteRead, locker2>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<strings_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<structKey, TestMapInterfaceKey_GrabBag_i1>]
[assembly: GoImplement<testing_package.B, testing_package.TB>(Pointer = true)]
[assembly: GoImplement<testing_package.T, global::go.runtime_internal_test_package.TestingT>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize1024_T))]
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize112_T))]
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize128_T))]
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize192_T))]
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize248_T))]
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize256_T))]
[assembly: GoFieldAccess(typeof(BenchmarkMemmoveKnownSize512_T))]
[assembly: GoFieldAccess(typeof(BenchmarkWriteBarrier_node))]
[assembly: GoFieldAccess(typeof(MyNode))]
[assembly: GoFieldAccess(typeof(TestCleanupAfterFinalizer_T))]
[assembly: GoFieldAccess(typeof(TestCleanupInteriorPointer_T))]
[assembly: GoFieldAccess(typeof(TestCleanupLost_T))]
[assembly: GoFieldAccess(typeof(TestCleanupMultiple_T))]
[assembly: GoFieldAccess(typeof(TestCleanupPointerEqualsArg_T))]
[assembly: GoFieldAccess(typeof(TestCleanupStopAfterCleanupRuns_T))]
[assembly: GoFieldAccess(typeof(TestCleanupStopMultiple_T))]
[assembly: GoFieldAccess(typeof(TestCleanupStop_T))]
[assembly: GoFieldAccess(typeof(TestCleanupStopinterleavedMultiple_T))]
[assembly: GoFieldAccess(typeof(TestCleanupUnreachableClosure_T))]
[assembly: GoFieldAccess(typeof(TestCleanupUnreachablePointer_T))]
[assembly: GoFieldAccess(typeof(TestCleanup_T))]
[assembly: GoFieldAccess(typeof(TestFinalizerType_T))]
[assembly: GoFieldAccess(typeof(TestGcArraySlice_X))]
[assembly: GoFieldAccess(typeof(TestGcRescan_Y))]
[assembly: GoFieldAccess(typeof(TestWeakToStrongMarkTermination_T))]
[assembly: GoFieldAccess(typeof(TintPointer))]
[assembly: GoFieldAccess(typeof(applyGCLoad_node))]
[assembly: GoFieldAccess(typeof(buildexe))]
[assembly: GoFieldAccess(typeof(doRequest_async))]
[assembly: GoFieldAccess(typeof(gcExecTest))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.arenaHint))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.dloggerImpl))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.gcControllerState))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.mheap))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.mspan))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.mstats))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.pageAlloc))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.pageCache))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.pallocData))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.scavengeIndex))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.scavengerState))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.semaRoot))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.timeHistogram))]
[assembly: GoFieldAccess(typeof(global::go.runtime_package.Δslice))]
[assembly: GoFieldAccess(typeof(go.@internal.abi_package.MapType))]
[assembly: GoFieldAccess(typeof(go.@internal.profile_package.Function))]
[assembly: GoFieldAccess(typeof(go.@internal.profile_package.Location))]
[assembly: GoFieldAccess(typeof(go.@internal.profile_package.Profile))]
[assembly: GoFieldAccess(typeof(go.@internal.profile_package.Sample))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.CallExpr))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Ident))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.IndexExpr))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.Package))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.SelectorExpr))]
[assembly: GoFieldAccess(typeof(go.go.ast_package.UnaryExpr))]
[assembly: GoFieldAccess(typeof(go.go.build_package.Package))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.ExitError))]
[assembly: GoFieldAccess(typeof(go.runtime.metrics_package.Float64Histogram))]
[assembly: GoFieldAccess(typeof(goroutineState))]
[assembly: GoFieldAccess(typeof(listedVal))]
[assembly: GoFieldAccess(typeof(listedValManual))]
[assembly: GoFieldAccess(typeof(listedValNIH))]
[assembly: GoFieldAccess(typeof(obj12))]
[assembly: GoFieldAccess(typeof(os_package.Process))]
[assembly: GoFieldAccess(typeof(runtime_package.MemStats))]
[assembly: GoFieldAccess(typeof(rwmutexReadWrite))]
[assembly: GoFieldAccess(typeof(rwmutexWrite))]
[assembly: GoFieldAccess(typeof(rwmutexWriteRead))]
[assembly: GoFieldAccess(typeof(smallPointerMix))]
[assembly: GoFieldAccess(typeof(tbFrame))]
[assembly: GoFieldAccess(typeof(traceback))]
[assembly: GoFieldAccess(typeof(ttiResult))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("chan_test.cs", 33, 13, 0)]
[assembly: GoBoundedGoroutine("chan_test.cs", 39, 13, 1)]
[assembly: GoBoundedGoroutine("chan_test.cs", 78, 13, 2)]
[assembly: GoBoundedGoroutine("chan_test.cs", 130, 13, 3)]
[assembly: GoBoundedGoroutine("chan_test.cs", 146, 13, 4)]
[assembly: GoBoundedGoroutine("chan_test.cs", 160, 13, 5)]
[assembly: GoBoundedGoroutine("chan_test.cs", 181, 17, 6)]
[assembly: GoBoundedGoroutine("chan_test.cs", 191, 17, 7)]
[assembly: GoBoundedGoroutine("chan_test.cs", 293, 9, 9)]
[assembly: GoBoundedGoroutine("chan_test.cs", 338, 9, 10)]
[assembly: GoBoundedGoroutine("chan_test.cs", 441, 9, 12)]
[assembly: GoBoundedGoroutine("chan_test.cs", 448, 9, 13)]
[assembly: GoBoundedGoroutine("chan_test.cs", 456, 5, 14)]
[assembly: GoBoundedGoroutine("chan_test.cs", 497, 5, 15)]
[assembly: GoBoundedGoroutine("chan_test.cs", 563, 5, 16)]
[assembly: GoBoundedGoroutine("chan_test.cs", 730, 5, 19)]
[assembly: GoBoundedGoroutine("chan_test.cs", 864, 5, 23)]
[assembly: GoBoundedGoroutine("chan_test.cs", 884, 5, 24)]
[assembly: GoBoundedGoroutine("chan_test.cs", 1091, 9, 27)]
[assembly: GoBoundedGoroutine("chan_test.cs", 1244, 9, 28)]
[assembly: GoBoundedGoroutine("chan_test.cs", 1291, 9, 29)]
[assembly: GoBoundedGoroutine("chan_test.cs", 1307, 9, 30)]
[assembly: GoBoundedGoroutine("chan_test.cs", 1491, 9, 33)]
[assembly: GoBoundedGoroutine("chanbarrier_test.cs", 33, 9, 0)]
[assembly: GoBoundedGoroutine("chanbarrier_test.cs", 46, 9, 1)]
[assembly: GoBoundedGoroutine("gc_test.cs", 412, 9, 0)]
[assembly: GoBoundedGoroutine("gc_test.cs", 1008, 9, 7)]
[assembly: GoBoundedGoroutine("map_test.cs", 362, 17, 0)]
[assembly: GoBoundedGoroutine("map_test.cs", 368, 17, 1)]
[assembly: GoBoundedGoroutine("proc_test.cs", 44, 9, 0)]
[assembly: GoBoundedGoroutine("proc_test.cs", 76, 5, 3)]
[assembly: GoBoundedGoroutine("proc_test.cs", 163, 13, 6)]
[assembly: GoBoundedGoroutine("proc_test.cs", 221, 17, 7)]
[assembly: GoBoundedGoroutine("proc_test.cs", 251, 13, 8)]
[assembly: GoBoundedGoroutine("proc_test.cs", 254, 21, 9)]
[assembly: GoBoundedGoroutine("proc_test.cs", 298, 9, 11)]
[assembly: GoBoundedGoroutine("proc_test.cs", 602, 5, 17)]
[assembly: GoBoundedGoroutine("proc_test.cs", 622, 5, 18)]
[assembly: GoBoundedGoroutine("proc_test.cs", 632, 5, 19)]
[assembly: GoBoundedGoroutine("proc_test.cs", 669, 5, 20)]
[assembly: GoBoundedGoroutine("proc_test.cs", 839, 9, 24)]
[assembly: GoBoundedGoroutine("proc_test.cs", 876, 9, 25)]
[assembly: GoBoundedGoroutine("runtime_test.cs", 520, 9, 0)]
[assembly: GoBoundedGoroutine("stack_test.cs", 235, 13, 6)]
[assembly: GoBoundedGoroutine("syscall_windows_test.cs", 306, 5, 0)]
[assembly: GoBoundedGoroutine("syscall_windows_test.cs", 1523, 5, 4)]
[assembly: GoBoundedGoroutine("traceback_system_test.cs", 56, 5, 1)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("runtime/abi_test.go", "abi_test.cs", "ABs2soKokoIACBIAEwSmgoKCgoKUAAkUgqbIgoKCgpSUgqaClAADEIKCkoKClKaClIKUgrg=", "70-70:1;99-116:2")]
[assembly: GoPositionMap("runtime/align_test.go", "align_test.cs", "ACUywriCgoKUgoKCgoKUgoKCgoK4goKmgoIACBKCgoKUpoKClIKCgrqSgoKCgriCAAkUooKClIKClIKClIKUgqbcgoK4xKiSpoKkgoK0pIKmlKaUlIK0goL2+oKCgqqigoKCgpQ=")]
[assembly: GoPositionMap("runtime/arena_test.go", "arena_test.cs", "ADZMgpTKpoKClIKUgpSCgpSUgoKUlIKClJSCgpSUgoKmlIKCppSCgpSUgoKUlIKCpqaCgoKCgoKUlIKCgoKClJSCgoKCgpTKlIKUlIKSgu6CgriUgoKCgoKCgqaCgsq4gqKC7oKCuJSCgoKCgqaCgoKCgtwACQiClKaClIIACAimpoKUuIKCgqaCgoKUgoKCgoKUuILKgoKCuIKUlIKCpoK4gri4gpSClIKUxIKUAAcQgoKCgtyCgoKClKaClIKCgoKClJSCpoKUgpSCuIKCAAgGgpamkoLKpoKCuIKCgpSClIKC3IKCgriCgqamgqaCgoKokoKCgoKClIKm5oKWppKCpoKClIKUgoLcgoKClIKUgoLcgoKCgqamgoKCgoKCpoKCgg==", "49-145:1;117-126:1.1;127-135:1.2;136-144:1.3;156-191:1;195-232:1;241-243:1;244-246:2;276-281:1;346-348:1;529-537:1;531-535:1.1", "", "573=Invoke/1/1/8", "", "575:65,576:13")]
[assembly: GoPositionMap("runtime/bitcursor_test.go", "bitcursor_test.cs", "AAwYgoKUgoKClIKCgpSC3IKCgpSCgoKUgg==")]
[assembly: GoPositionMap("runtime/callers_test.go", "callers_test.cs", "ABAcgqaCpoKClIL2ooKCgoKClIK4goKUlIKClJQABBCCgsqClJSCgoKClJSCuILWpriSgpSCgoKUgpSmppKSgoKClJSClJTaopSSgoKUgoKm1oKUgoKCuLaCgpSCgoKmuJSmgoKCgoKmkoKClIKCgoKmgpSUlILEpriSgpSCgpSCgpTEpriSgpSCgpSCgpTEyoKmkoKUgoKCgqiCtoKYooKmkoKUgoKCgrqCgsiCmrKCpoKClIKClIKCuIKCgpQACgaClJSUlJS4ooKCgoKUgpSmooKCgoKUgpSUgoKClKKCgoKClIKUlKSkpKSkpKSkpKSkpKSkpLiClLiigoKCgpSClNaCggAKFoKCAAgSlIKUgoKmqJKCgqaCgpSCgoKClIKClII=", "99-107:1;117-130:1;118-125:1.1;139-143:1;144-148:2;155-160:1;162-168:2;169-174:3;175-180:4;186-191:1;192-196:2;197-211:3;198-203:3.1;204-210:3.2;205-208:3.2.1;221-228:1;242-249:1;265-276:1;291-302:1;344-347:1;348-351:2;352-355:3;435-438:1;467-482:1;483-487:2;504-511:1", "", "219=Invoke/1/1/14;226=Invoke/1/1/6", "572:17", "110:94,111:9,129:58,130:9,131:106,132:13,156:102,157:9,161:60,162:9,175:59,176:9,183:101,186:9,190:59,191:9,196:59,200:9,207:60,208:9,214:102,215:9,220:66,221:13,227:72,229:17,247:104,248:9,272:101,273:9,299:106,300:9,326:114,327:9,536:61,537:9,552:61,553:9,573:72,574:9")]
[assembly: GoPositionMap("runtime/chan_test.go", "chan_test.cs", "ABQigoKCgpSClIKCkoKUgpKClIKCpqTWpNaCppSCgpSCkoKUgoKmpNamlIKClIKCgoKmgIKkgILIlIKCooKUgoKCuKaCkoKmgoKCypKCpoKCgpSCvKKCgpKCuIKCooKCgpSmgoKCpoKUgoLKlIKClIKUgrrEgoKClIKCgpLWtoKCggAHJgAOAoKClIKCgoKCsgAJCIKUlIL4gsySgoKUgoKCgoKyAAkIgpSUgviCyqaCgoKCgpKSgoKC5oKCyLSCggAIDJSUlIKCgoKCgoKCggABEOKCkpKClJSSgpSmkoKCgtSCgsaCgsaCgsaCgsiUkoKCgtSCgsaCgsaCgsaCgsiUgpSCgoKUgoKCgpSCgoKCgoLigoKCABAM5riSgqS0tAADENKCgoKUgtaChIKC+AANDoKCgoKCgoKigoKUlIIACQqCgoKCgpSCyoKClJSClpKCgrKUgpSUyoKygoKClIKCuIKCgoKUgsqKwoKUooKUlKaCgoK4lJSmgoKUggACKAARAoKC7pSUgqaClJSCgoKSyIKCgrimgoKmsgAMCpSmkpSUgoL2poKCgpS0ppSCgpSCgoKCuAASEIKCgpSCgqamkraCgqamgoIADwqCgoKClJSCgoKUlIKCgpSUgoKCgpSUgoKClJSCgoKUyoKCkoIACxCCgoKCgoK0tOyCgoKCgsLCggAOCriCAA4OpoKCgoKigoK0tOyCgoKCgsKC+Pj4AAsQgoKCgoKClILcgoKCkoKClILcooKCgoKCgqKCgoKUgoKCgoKUgoKCuKaCuIKmgqaigoKCgoKCooKCgoKClKaClKKCgoKClIKCpqaCgriCpoKmgqaCpoKmgqaigoKCgoKCgsSUgoKUgoKUAA4OgpTElIKCgsSCAAoMgoLGpoKCuKKCgoKUlIK4goKCgoL6goSSgoLKsoKCgoKCgoKCooIACQqmgoKm1oKCgpKC1gAJFoKCgpSC", "28-31:1;33-36:2;63-66:3;105-108:4;120-124:5;133-137:6;153-157:7;161-168:8;211-217:1;250-259:1;282-291:1;312-335:1;361-366:1;367-372:2;374-402:3;403-431:4;452-468:1;518-524:1;557-566:1;571-580:2;604-611:1;653-665:1;666-674:2;698-705:1;709-711:2;727-765:1;787-793:1;794-800:2;801-807:3;808-830:4;809-815:4.1;816-822:4.2;823-829:4.3;835-842:1;846-858:1;866-885:1;867-877:1.1;893-903:1;911-930:1;935-945:1;951-960:1;970-991:1;1013-1026:1;1027-1040:2;1080-1101:1;1102-1124:2;1146-1152:1;1158-1163:1;1175-1183:1;1196-1204:1")]
[assembly: GoPositionMap("runtime/chanbarrier_test.go", "chanbarrier_test.cs", "ABIm5IKKlIKiAAoMkriCgqaCgqaCgqaCgoKCgoKUgoKCgoKCgoKClJSClKiS", "30-35:1;37-39:2;67-79:1")]
[assembly: GoPositionMap("runtime/checkptr_test.go", "checkptr_test.cs", "ABscpoKmgpSCgqYADiSykoKCgpSCgpSUggAODKaCpoKUgoKmvrKSgoKClIKClJSC", "48-63:1;90-105:1")]
[assembly: GoPositionMap("runtime/closure_test.go", "closure_test.cs", "AAwWooKA2KKCgoD8ooKCgoLaooC2ooK4ooC2ooI=", "13-13:1;20-20:1;29-32:1;37-37:1;47-47:1", "", "43=Invoke/1/1/3")]
[assembly: GoPositionMap("runtime/complex_test.go", "complex_test.cs", "AA4cooKCgoKClKaigoKCgoKUpqKCgoKCgpSmooKCgoKClKaigoKCgoKU")]
[assembly: GoPositionMap("runtime/coro_test.go", "coro_test.cs", "AA8eggALGIIACQqCgoKUgpQAChaCAAgKgpSCgpSCgpSCgpSC", "28-30:1;53-55:1")]
[assembly: GoPositionMap("runtime/cpuflags_amd64_test.go", "cpuflags_amd64_test.cs", "AA8YgoKCgoI=")]
[assembly: GoPositionMap("runtime/crash_test.go", "crash_test.cs", "ADJKgqSCtIK0+pSCgqaCgoKCuAATHqKCpoKUgoKmpqKUgqailIKmlIKCgpSCgpSCgoKUpqYACQSigpSUgoKCgpSCpoKUgoKkgoKCpriUtoKAtqSClIKUgqaUgoKCgsqCgoKCgraCpoKCpJKClJQACAaCgoKCggANCIKIgoKUlJSCgriCpgALEJSUgoKC+ILmguaC5oIACAaUlIKCgviCgu6ClIKCpoIACQiCgoKCAA4IgoKIggAPCoKCioIADQqCgoaCAA0KgoKGggAOCoKCiIIADAqCgoSCAA4IgoKIggAOCIKCiIIADAiCgoSC+JSUgoKCuIKCkpKCgpSUgpQACAaCgoKCAAkIgoKCggAJCIKCgoIACQiCpoKCAAkIlKaCgoK6kpSCpoKCpoKCpoKmgqa4goKCyoKClIL2lIKCgriUlIKCgriUlIKCgoK4lJSCgoKCAAsIgoKCgoIACQiCgoKCgriCgoKCgpS4lIKCAAkIggAIBoIACAaCgoIAEgiClIKCpoKClIKUgpSClJSCgoKSgqaCtoKCgoKCppQACwSCgpSClIKCpoKCAAgGgoKUgpSCgqaCguaCgpSClIKCpoKCuIKCgpSCgpSCgu6UpoKCAAgSgoKokoKCgpSCgoKCuIKC2KKUgoKuwoKCgoKCpoKUlMqCgoLKtPaCgpSC3IIADgqmpKSCyoKClIKSgoKCgoKUABEGpIKClIKmlKSktLTGgryigoKmppSUgoKUgoKClgAIBIKCgoKCgoKAggAKCIKCgoKCgoKAggAKCIKCgoKCgoKAggAOCpKCpoKCgoKUgIKklIKClKaCgqamqqKCgoIACAiClIKCgoKUgpSCgpSCgoKCgoKmgpSUlLSCuOiClIKUgpSCgoIACQyigoKCggAJDqIAHUKCgoIACAqCpoKC+IKCgoKCACEIgpSCgoKCgpSmgoKCgoLcgoKCgoLcgoKUgqaClIKCgpTKyoKCgoKC3IKCgoKCAAoOgtyCgoKC", "170-220:1;174-174:1.1;445-454:1;446-452:1.1;508-511:1;512-516:2;517-521:3;522-525:4;526-529:5;530-532:6;544-546:1;787-798:1;928-934:1;1176-1246:1;1179-1186:1.1;1190-1197:1.2;1201-1223:1.3;1227-1234:1.4;1238-1245:1.5;1257-1263:1", "", "", "", "219:55,220:13,619:57,620:13,747:46,748:9,1064:94,1065:9,1253:46,1254:13")]
[assembly: GoPositionMap("runtime/debuglog_test.go", "debuglog_test.cs", "ACREgoL4goKCgoIACAaCgoKCgoIACQiCgoKCgoKC+IKCgoKCgoKCuIKClIKUgpaSgoKCgoKSgoKCgoKUgoKCyoKUlKamgoKUgoKCqJKCprj4gqaClIKCgoKClKaCgpSUpoKUlIKUgoKCgoKC", "98-119:1")]
[assembly: GoPositionMap("runtime/decoratemappings_test.go", "decoratemappings_test.cs", "AA0c3AALGIKClJSCggAMCoKCuIKClIKClKaCgpSClA==")]
[assembly: GoPositionMap("runtime/defer_test.go", "defer_test.cs", "ABEeooKCpv6ilIKCpoKmgtiSgoKmgpSYooKUgoKmgqb+opSCgpSCgqiClIKCppKCkoKkttqipIK2AAEWAAkCgoKCpoKCgqaClN7CgoKCpoK4goKmggAMGoKCzJKCpoKCqJKCgoKCgoKUgoKUgpSClIKUgpSClILKkqaCuIKCgpSClJaS1oKCgoKUgqamgoKmAAMU4oKCgoKCpoKCgoKUlLiCppSUgoKUgriCgpSClAADEMKCggAGELi2goKmgqSSkqaClJT+gsqClIKCgoKCgoKUpoKCuIKClJSCkqaCgpSUlpSCgriClIKUgoKClIKClIKClIKCgoKUlKKCgriCkoKClIKCgoKUgpSClIKCkpKCgoKCgoKCgoLKkoKCgpKC", "16-20:1;31-35:1;46-50:1;62-66:1;81-90:1;95-97:1;116-118:1;132-137:1;138-143:2;144-146:3;155-160:1;161-171:2;162-170:2.1;213-235:1;238-240:2;242-244:3;249-251:4;252-254:5;264-271:1;300-310:1;320-322:1;392-403:1;414-416:1;417-432:2;420-420:2.1;424-429:2.2;425-427:2.2.1;444-446:1;447-461:2;448-456:2.1;449-451:2.1.1;453-455:2.1.2;457-459:2.2;462-465:3;477-480:1;481-500:2;482-494:2.1;483-489:2.1.1;484-486:2.1.1.1;490-492:2.1.2;495-495:2.2;496-496:2.3;501-516:3;504-507:3.1;511-511:3.2;515-515:3.3", "", "450=Invoke/1/1/15;486=Invoke/1/1/2;495=Invoke/1/1/3;517=Invoke/1/1/19;518=Invoke/1/1/12;539=Invoke/1/1/15;542=Invoke/1/1/3", "485:25,493:21,523:29,529:25,551:21", "21:58,22:9,39:70,40:13,57:50,58:9,73:70,74:13,95:57,96:9,137:61,138:13,154:52,155:9,160:52,161:9,166:52,167:9,180:55,181:9,186:55,187:9,187:61,191:13,238:54,239:9,263:66,264:9,268:65,269:9,275:71,276:9,278:71,279:9,293:62,294:9,329:47,330:9,349:53,350:9,425:140,426:9,447:92,448:9,453:60,458:56,459:13,459:104,460:17,477:92,478:9,480:50,481:9,481:56,482:13,482:104,483:17,490:98,491:13,513:50,514:9,519:62,520:17,520:110,521:21,526:104,527:17,531:56,533:56,549:56,554:56")]
[assembly: GoPositionMap("runtime/ehooks_test.go", "ehooks_test.cs", "ABgagoKmAB9IgoKmgoKCgoKCpoKCuII=")]
[assembly: GoPositionMap("runtime/env_test.go", "env_test.cs", "ABAalICClKSCgqaClICCpICCpICCpICCpICCpA==")]
[assembly: GoPositionMap("runtime/fastlog2_test.go", "fastlog2_test.cs", "AAwahqKUgpSUgoKClJSC")]
[assembly: GoPositionMap("runtime/float_test.go", "float_test.cs", "AAoWgriCgrg=")]
[assembly: GoPositionMap("runtime/gc_test.go", "gc_test.cs", "ACg6goKClIKCgtiCupSCgoKC+IKCgoiCgoKUAAoEgoyCgoKCgpSClIKCAA8KggAAFIKCgoKUgoKCgpSCgsqCgoKCgoKCgpSmgoKCABEMpoSSgoKKAAYQgoK4lJKmgpzCgoKmgpSUggAMCIKC3IKCgviCgpSCuIKClKauAAkMlIKUgqaUpqaCgrqkgriygoKmgoKCgriCppTKlAAUDIKClIKCgoKmpoKCgoKCguaiiIKCgpSClIKigoKCpqaC6IKClIKCkoKkpMiCgoKUgpSC2JSmgoKUpoKSgpTMkoK4iLKCgriCgriU9oKCgoLogoKUgoKUgsaCgsa0gtqigoKCgqaCgqYACgbKgoKYiIKCgoKmuIKCgoKSgoKCgoKkAAgIgpSSggARCLKmuIKCpoKCgsqCyoKCpoKCgqaUlJKCgoKClIKUlKKCgqqigpKClJSSgqaCgoIACgSClJqIgoKClIK4lJSClJKCpoKCgriCgpSCgoKmlMrGgpSokoSCppKCgpSCgoKUgoKmuKaigoKCgpKCpoKCgoKCgpSmlILKgqSClIKCuJSigoKClIIACAaCgpSClIKCgviCgpSClIKCgriC9oKEioKmpoKCgrim3IKSgpTKppSWkrKCkoKCuKYACxiClAANBIKCgoKUgqaCgoKUlII=", "316-324:1;348-356:1;369-378:1;380-382:2;507-515:1;522-535:2;537-540:3;607-612:1;613-616:2;636-648:1;652-679:2;698-715:1;725-728:1;750-759:1;837-840:1;841-850:2;857-860:3", "", "451=Invoke/1/1/2", "452:25", "737:57,738:9")]
[assembly: GoPositionMap("runtime/gcinfo_test.go", "gcinfo_test.cs", "AFMmkoKCgoKCgoKUgoKCgoKCgpSCgoKUgoKClIKCgpSCgoKUgoKClIKCgpSCgoKUgoKCpoKCgoKCgoKCgriCggAHEJSmgoKUptwAChaUAAoWAAwagqQACBAACBAAChQAFR6SkpK06IKCgg==")]
[assembly: GoPositionMap("runtime/gomaxprocs_windows_test.go", "gomaxprocs_windows_test.cs", "ABIYgoKmgoKUgriCgsqCgoKClII=", "34-42:1")]
[assembly: GoPositionMap("runtime/goroutineleakprofile_test.go", "goroutineleakprofile_test.cs", "AOEDILiCggACFgADJpIABxCCgpS4uKKCgriigpSmABYuooKCgoIACBKmlLiCgpaSgoKCpoKmlMgAIV4ACBQAGkIAuAHoA4KUpoKCprLSlMqmpoKUgoK4gqa4uIKmpoKGopSCgoKmgriUpqaClLjYgoKCuIKClIKUgtyC", "52-70:1;73-77:2;80-85:3;110-152:4;492-599:5;501-597:5.1", "", "606=Invoke/1/14/1,Invoke/2/14/4,Invoke/3/14/7,Invoke/4/14/10,Invoke/5/14/13,Invoke/6/14/16,Invoke/7/14/19,Invoke/8/14/22,Invoke/9/14/25,Invoke/10/14/28,Invoke/11/14/31,Invoke/12/14/34,Invoke/13/14/37,Invoke/14/14/41;640=Invoke/1/2/1,Invoke/2/2/4;649=Invoke/1/6/1,Invoke/2/6/5,Invoke/3/6/8,Invoke/4/6/11,Invoke/5/6/14,Invoke/6/6/18;676=Invoke/1/62/1,Invoke/2/62/4,Invoke/3/62/10,Invoke/4/62/14,Invoke/5/62/18,Invoke/6/62/22,Invoke/7/62/27,Invoke/8/62/31,Invoke/9/62/34,Invoke/10/62/38,Invoke/11/62/41,Invoke/12/62/44,Invoke/13/62/47,Invoke/14/62/51,Invoke/15/62/54,Invoke/16/62/57,Invoke/17/62/60,Invoke/18/62/64,Invoke/19/62/67,Invoke/20/62/70,Invoke/21/62/73,Invoke/22/62/76,Invoke/23/62/80,Invoke/24/62/85,Invoke/25/62/90,Invoke/26/62/93,Invoke/27/62/96,Invoke/28/62/100,Invoke/29/62/102,Invoke/30/62/104,Invoke/31/62/106,Invoke/32/62/110,Invoke/33/62/116,Invoke/34/62/121,Invoke/35/62/126,Invoke/36/62/131,Invoke/37/62/134,Invoke/38/62/146,Invoke/39/62/149,Invoke/40/62/153,Invoke/41/62/157,Invoke/42/62/162,Invoke/43/62/166,Invoke/44/62/169,Invoke/45/62/174,Invoke/46/62/179,Invoke/47/62/182,Invoke/48/62/187,Invoke/49/62/191,Invoke/50/62/194,Invoke/51/62/197,Invoke/52/62/200,Invoke/53/62/203,Invoke/54/62/208,Invoke/55/62/211,Invoke/56/62/215,Invoke/57/62/219,Invoke/58/62/223,Invoke/59/62/226,Invoke/60/62/229,Invoke/61/62/234,Invoke/62/62/237")]
[assembly: GoPositionMap("runtime/hash_test.go", "hash_test.cs", "AB4ugoKUgoKCgoKCgoLKgoKUgoKCgoKCgoIABCAACwKCgoKCgoKCgoKCgoKCggAKFoKUgpSClIKUgpSCgpSCgoKmlIKCgoKCpqiSgoKClNiSgpSCgoKCgoKCgoKCgoLKqJKCgoKUgoKClNiSgpSClIKUgoKClJSipqaCgoKCyoKCgoKCgoKmzJKClIKUgoKCgoKCgoKCgoKCgoKUlLqSgpSClIKCgoKCgoKCgpSigoKosoKClIKCgryigpSClIKUgoKCgoKClKKCgpSigoKUgoIAECKClIKUgpSClIKUgu6ClKKUgpSClILUgu6ClKKUgpSClILUgu6ClKKUuJSClILUggAIFKaClKKUuJSClILUgqiSgpSClIKUgoKCgoKCgoKCgpSCgoK4lJSCpoKCgqaCgoIACRSClJSCgoKCgoKCgoLekoKUgoKCgoKCgsSigpTKlIKUlIKCgoKCppQACwqSgpSCgoKC1KKCgoKCgoKCgoKCgoKCgoLK6JKCgoKClAAIBoKmgoKCgriCgoKCgpTcooK4opSClKaCgoKCAAkEAAsYhqiCgoKCgoKmgqaCpoLmlIKsgoKCgoKUgoKUgoKUgoKUgoKUgoKUgoKUgoKUgqaCpoLcooKCgoKUpqKCgoKClKaCgpSCgoKClIKCgoKCpoKCgg==", "696-719:1;726-775:1")]
[assembly: GoPositionMap("runtime/heap_test.go", "heap_test.cs", "AAsaxIKm")]
[assembly: GoPositionMap("runtime/hexdump_test.go", "hexdump_test.cs", "AF4kooKCgoKCuIKCppqUiL6KlAADEIKClK6CgoIAAhaCgoKCAAgWgpTKgpaSgpSCpqaCgoKCgoKUpvyUgpQ=", "19-26:1;77-82:2;92-97:3")]
[assembly: GoPositionMap("runtime/histogram_test.go", "histogram_test.cs", "ABAeyqaCgpSmgoKCgpTKgoK4goKCgoKCuIKClIKmgoKUgqamgpSCgoKmABUsgoI=", "", "", "87=Inf/1/2/1,Inf/2/2/20")]
[assembly: GoPositionMap("runtime/iface_test.go", "iface_test.cs", "ABgygoKCgoIACBKCgoKCggANHJKCpoKCgqaCuKKCuKKCuKKCuKKCAAkIgoKCpoKCyqKCuKKCuKKCuKKCuKKCuKKCuKKCgriigoK4ooKCuKKCgriigoK4ooKCuKKCgriigoK4ooKCuKKCgriigoK4ooKCuKKCgriigoK4ooKCuIKCgoKUgqaSgqaCuIKCgoKUgqaSgqaCAAsIgpiioqKioqKioqKioqKitrKSgoIAHDyCgqYAEQaCgoKCpoKCpoKCpoKCpoKCpoKCuIKCgqaCgqaCgriCgoKmgoKmgoK4goKCpoKCpoKC", "63-67:1;99-103:1;104-108:2;262-266:1;282-286:1;297-297:1;298-298:2;299-299:3;300-300:4;301-301:5;302-302:6;303-303:7;304-304:8;305-305:9;306-306:10;307-307:11;308-308:12;309-309:13;310-310:14;314-319:15;356-387:1;357-361:1.1;362-366:1.2;367-371:1.3;372-376:1.4;377-381:1.5;382-386:1.6;388-404:2;389-393:2.1;394-398:2.2;399-403:2.3;405-421:3;406-410:3.1;411-415:3.2;416-420:3.3;422-438:4;423-427:4.1;428-432:4.2;433-437:4.3")]
[assembly: GoPositionMap("runtime/import_test.go", "import_test.cs", "ACBEgoKmgqaC")]
[assembly: GoPositionMap("runtime/lfstack_test.go", "lfstack_test.cs", "ABQuwoKCgqaCpoLKgoKmgriCpoKmgoKUgriCgpSCuIKUgriCgoKCgqaUgoKCgpSCgqKUgoKCpqaCpoKCgoKCgpSCgqaClII=", "102-112:1")]
[assembly: GoPositionMap("runtime/list_manual_test.go", "list_manual_test.cs", "ACA+gqaCpoKClIKUgpSClIKCgpSCpoKCgpSCpoKCgpSCpoKCgqaCgqaigoKUgriCgpSClIKUgpSUgoKUgoKUgoKCpoKCpoKClIKUgpSClJSCgpSCgpSCgoKmgoKmgoKUgpSClIKUlIKClIKClIKCgqaCgqaCgpSClIKUgpSCgpSCgoKmgoIACBSCgoKmgqaCgpSClIKUgpSCgoKUgqaCgoKUgqaCgoKUgqaCgoK4ooKClIK4goKUgpSClIKUlIKClIKClIKCgriCgpSClIKUgpSUgoKUgoKUgoKCuIKClIKUgpSClJSCgpSCgpSCgoK4goKUgpSClIKUgoKUgoKC")]
[assembly: GoPositionMap("runtime/list_test.go", "list_test.cs", "ABIogsqCgpSClIKUgpSCgoKUgqaCgoKUgqaCgoKUgqaCgoK4ooKClIK4goKUgpSClIKUlIKClIKClIKCgriCgpSClIKUgpSUgoKUgoKUgoKCuIKClIKUgpSClJSCgpSCgpSCgoK4goKUgpSClIKUgoKUgoKCuIKClIKCgoKClKaU")]
[assembly: GoPositionMap("runtime/lockrank_test.go", "lockrank_test.cs", "ABggkoKCgoKClJSCgpSC")]
[assembly: GoPositionMap("runtime/malloc_test.go", "malloc_test.cs", "ACA4gqamgpSCgpSUuoKmgpSWhIKUugAPIIKCkoKCgpSCgsqEpoKmgqaCgpSUgpSCgpSCuIK4gviCgoKClIKCuIIACAiCgpSClIKCgqaCgqaCAAsSgoKUggAIEoK4poKCgoKCpoKCyu6mlAAICJIADiaCgpSUgsqClAAdBvyCgqaClIKCgoKUpoKCgoKUprSCgriUgoKCggAKFqSSgoKmprjGppSClKKCgqaCuNimlIKUgoKigoKClIKmgrjcptaCgoKCgoKUgsr6goKUgoKCgpSCppKCgoKCytiCgoKCgoKCooKClJSCgpSCysaCgoKCgqKCgoKCgoKUgoKUlLgADBamlIK4goKSgqSk/pSCgqaCpsqCuIKCgoKCgoKUgpSCgoKCgpSUuAAMCIKCgoKU1IKCgoK4goKCgoKCgpQAEhTGgoKCgtyClIKUlKampoKClIKUgsrKgoKCgpSCpoKigu6igoK4ooKCuKKCgviigob4ooKG+KKChgAHEKKCgriUgoKSgrSCxrimgoKCgrimgoKmpqKCgoKUgoKUgoKCpoKCgqaClKaigpKUgraClIKmgoIACAaCgoKCgoI=", "38-43:1;44-58:2;45-57:2.1;59-66:3;60-65:3.1;142-151:1;288-593:1;289-298:1.1;300-307:1.2;309-315:1.3;317-325:1.4;334-347:1.5;336-341:1.5.1;349-369:1.6;360-365:1.6.1;371-398:1.7;385-394:1.7.1;409-424:1.8;426-453:1.9;455-481:1.10;466-471:1.10.1;483-508:1.11;491-504:1.11.1;510-592:1.12;533-542:1.12.1;762-773:1;778-784:1;789-792:1;826-828:1", "", "70=Invoke/1/28/1,Invoke/2/28/1,Invoke/3/28/1,Invoke/4/28/2,Invoke/5/28/2,Invoke/6/28/2,Invoke/7/28/3,Invoke/8/28/3,Invoke/9/28/3,Invoke/10/28/4,Invoke/11/28/4,Invoke/12/28/4,Invoke/13/28/5,Invoke/14/28/5,Invoke/15/28/6,Invoke/16/28/6,Invoke/17/28/7,Invoke/18/28/7,Invoke/19/28/8,Invoke/20/28/8,Invoke/21/28/8,Invoke/22/28/9,Invoke/23/28/10,Invoke/24/28/11,Invoke/25/28/11,Invoke/26/28/12,Invoke/27/28/12,Invoke/28/28/12", "605:25")]
[assembly: GoPositionMap("runtime/map_benchmark_test.go", "map_benchmark_test.cs", "ABUouKKCgpSCgoKUgoKCgoKCAAkOpKSCpoKilIKCgoKUgoLKooKClIKCgpSCgoKCgoLKooKClIKCgpSCgoKCgoK4ooKCgqaCgoKUgoKCgoKCyqKCgpSCgoK4ooKCgoKCuKKCgoKCgoK4ooKCgoK4ooKCgoK4ooKClIKCgriCgoKCgpSigoKUgoKCuIKSgoKClIKCyoKSgoKClIKCyoKSgoKClIKC3JSCgoKCgpSCgriCgoKCpoKClKaosoKCgpSCgoKUqLKUgpSCgoKCgoKCgriC9IKCgoKUlIKCgpS4ooKCuKKCgoKCuMaCgoKCgoKCuKKCgoK4gpKCgoKCggAQIqKCgoKCAAkIgoKSgoKCgsqCkoKCgoIAFA6CgoKCkoKCgoKmkoKEgoKmkoKEgoIACRKilIKmgoKCpqKUoraCgoIABhKigoK4ooKC6IIAGTTcooKSgqbKgoKSggAaLqKCgpSmgoKClKaCgoKCgpSmgoKCgoKUpoKCgoKClKamgoKClKaigoKUpoKClKSkpKSkpKSkzrKokoKClKb8gpSmgoKCgpSCuKKCgoKCgoKClIKiggAaCoKCgoKCgoKCgoKmtIKUgoKmgoKClIKigsqCgoKCgoKCgoKC1qKClIKCgoKClIK4goKCgoKCgoKCgsqigoKCgoKUgpSCgqamgoKCgoKCgoKCgtiygpSCgoKClIK4goKCgoKCgoKCggAFEgAIAoKUgoKClIKCgpS4goKCgoKCgoKCggAOCsKClIKCypSUgoKClIKCgqaUuIKCgoKmgoKCgoKCgoKCgq7igpSCgoKUgoKClLiCgoKCgoKCgoKCruKClIKCgoKUgoKUuIKCgoKCgoKCgoLY0oKUgoKCgpSCuIKCgoKCgtiygpSCgoKClIIACwiCgoLWooKUgoKCgpSCuIKmuIKCgoKCgoKCgoKqwoKUgoKCgpSCuIKmooLKgoKCgoKCgoKCgqaigoKUgoK4goKCgqaCgoKCpqKCgoIADwiCgoKCgqaigqKUgoKCuIKCgoKC", "220-229:1;234-243:1;248-257:1;331-337:1;338-344:2;387-395:1;419-429:1;421-427:1.1;430-440:2;432-438:2.1;445-473:1;447-454:1.1;455-463:1.2;464-472:1.3;558-568:1;560-566:1.1;571-577:1;573-575:1.1")]
[assembly: GoPositionMap("runtime/map_test.go", "map_test.cs", "ACA+4pSClIKmgoK4goKUgqaCggAJCoKClIKCgpSClJSCvKKCpoKCgqqigqaCgoKmgsqCgoKUgoLcgpSCgoKCgpSCguqSgoKCgoL4goK4goKUgoKCgpSClIKUlIKCpoKUggAPEoKCgoKCgoKCgoLcgoKUgoKClIKUgpSUlIK4goKCgqaClIKUguiCgoKUgoKUgqaClJSCAAgQooKClIKUgoKCgpSUgqaCpoK4goKClIKCgoKUgoKSgoKCgpKClIKSgoKUgoKCkoKCgrKUpqaUgqaCpoKCgpSCgoKUgoKCsoKClIKCgpKUkuqChIKClIKClILugoKCgoKCgpSClIKUgpSCvKIAChiSAAoWgoKCzqKCgpSmgqaCpoKCgoKUlJSCuIK6toKClIKUgqaCgsqCgoKUlKbatoKUgpSCpoKCpoKCppSCyqa4goKUgoKmgqKUgqaCooKClJSC6IKYhIKCgpSUgoKCgpSC+oKYhIKCgpSUgoKCgpSCgoIABRCigtyCgoKUgpSCgpSClIKClIKUgoKUgrqClIKClIKmooKUgoK+soKUgoKCgoK4goKUgoKCgoK4goKUgoKCgoL4goKUgoKCgoL4goKUgoKCgoL+soKUgoKClIKC3IIAEgaEAAIggpSCgpSCgpSCgpSCgpSCgpSCgpSCgpSCggALEIIACQyCpoIAH0yClIKCgoKmgoKSlJKUkpSSlJKUkpSSlJKUkpSSlJKUkpSSlJKUkpSSlKKUkpSilJKUopSilKKUopSilKKUopSilJKmopSiuIKC5oKUgoKCpoKCpoKCgpQADQ7CgoKCpriCgqaCgoKCgpSCuIKCgqaCgoKCgpSCyoKCgpSSgoKCuIKCpoKC7riCgoK6koKC3IK4goKClIKCppKCgpSUgoKCgoKmgoI=", "327-331:1;332-337:2;340-347:3;593-595:1;601-607:2;679-682:1;686-689:2;693-696:3;700-703:4;721-725:1;932-934:1;935-943:2;936-941:2.1;944-946:3;947-949:4;950-952:5;953-955:6;956-958:7;959-961:8;962-964:9;965-967:10;968-970:11;971-973:12;974-976:13;977-979:14;980-982:15;983-985:16;986-988:17;989-991:18;992-994:19;995-997:20;998-1000:21;1001-1003:22;1004-1006:23;1007-1009:24;1010-1012:25;1013-1015:26;1016-1018:27;1019-1021:28;1022-1024:29;1025-1027:30;1028-1030:31;1032-1034:32;1035-1037:33;1082-1097:1;1099-1115:2;1124-1141:1;1181-1187:1", "", "484=Repeat/1/2/6,Repeat/2/2/7;497=Repeat/1/1/7;772=Invoke/1/1/4", "776:31", "1005:70,1006:13")]
[assembly: GoPositionMap("runtime/mcleanup_test.go", "mcleanup_test.cs", "ABgggoKCgqiKgpKClJSCgpSCggAKBoKCgoKoioKSgpSUgoKCgpSCgoKC1oKEAAsGgoKCgqiKgpKUkoKUlIKCgpSCgoKCgpSCgoIADgiCgoKCqAAAEIKCgpKClJSCgoKClIKCgoIADQaCgpiKgoKUgoKClIIACgaCgpiKgoKUgoKCgoKUggAKBoKCgqiKgpKClJSCgoKCgoKUgoKCggAKBoKCgoKoioKSlIKCkpSCgoIADwaUgoKCgqauioKSgoLmkoyClIKCgoKCgoKUgoKCgqaUgoKCgoKmggAMCKKCgqiKgpQACQSigoKoipKClAAGIgARAoSKgg==", "20-39:1;30-35:1.1;49-70:1;59-64:1.1;81-81:1;88-111:1;98-100:1.1;101-106:1.2;130-156:1;145-150:1.1;166-183:1;176-178:1.1;190-209:1;200-202:1.1;217-240:1;227-232:1.1;252-269:1;262-264:1.1;278-287:1;298-298:2;320-330:1;326-328:1.1;346-350:1;357-359:2;363-367:1;374-377:2;404-404:1", "267=runtime.Cleanup.Stop", "", "", "328:63,329:9,400:65,401:9,422:65,423:9")]
[assembly: GoPositionMap("runtime/memmove_test.go", "memmove_test.cs", "ABoqgoKUgoKClIKCgpSClIKCgoKCgqaCgpSUgoIABxCCgpSCgoKUgoKUgoKCgoKCpoKClJSCggALEIKCpoKClKaCgqaCgpSmgoKCgpSClIKCgoKCgoLugoKCgpSCgpSCgoKClJSCggAGEpKCupKClIK6koKCgoKmpoKCgpTaooKmlIKUgoKClJSEkoKCgpSClJSCgoKCgoKClKaCpoKCgoIACBKCgoKCyri4goKCgoKCyoKCgoKCyoKCgoKCgsqCgoKCgsqCgoKCgoLKgoKCgoKCooKCuKKCgu6CgoKCgsqCgoKUgoKUgoKCgoKmgoKUlIKC7oKCgpKCgriCgpKCgtyCgoKCkoKC3IKCgpKCgu6CgoKCggAICoIAECqygoKUgoKClJSUgoKCgpSUooKCgu6igoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCgriigoKCgoK4ooKCgoKCuKKCgoKCggAJDrIABRSCsoKygoKCAAoSopSCgoK4lKKUgoKCuJSilIKCgriUopSCgoK4lKKUgoKCuJSilIKCgriUopSCgoK4lKKUgoKCuKailIKCgrimopSCgoK4pqKUgoKCuKailIKCgriUopSCgoK4lKKUgoKCuJSilIKCgriUopSCgoK45qKIlIKCptSiiJSCgqbUooiUgoKm1KKIlIKCptSiiJSCgqbUooiUgoKm1KKIlIKCpg==", "232-269:1;246-255:1.1;276-279:1;292-299:1;303-309:1;313-320:1;324-330:1;334-341:1;350-355:1;357-362:2;368-374:1;412-417:1;421-426:2;434-439:1;446-451:2;457-463:1;510-517:1;1061-1061:1;1062-1062:2;1063-1063:3;1069-1076:4")]
[assembly: GoPositionMap("runtime/metrics_test.go", "metrics_test.cs", "ACM8goKCgoKClAALBpSmgoKmgoKYooKUgoKCupKCgoKktLS0tLS0tLS0tLS0tLS0poKClJSCprS0poKClJSC2AAMFuq0AAsUgoKUxrS0tLS0tLS02oKClKaCpoKUgpQAJgTugoK4goKmgpaWjIiGAAAggoKAgoKkgoLKgqaktLS0tLS0tLS0tLS0tLS0tLS0tLS0goKCxrS0tLSCxoLagoKUgpSClICCpICCpIKUgpSAgraClICCpICCpICSpICSpIKCgpSCgoKCpoKCgoKCgpSClIKUgpSC3IKUgpSCuKKmgqaCgoKC2oLKgoKmloKCypSCgoKCgoKClIKUgoKWkoKCkoKUgpKkgoKk2LiCgoKUuKaCgoKClJSCgoLGgoKCxoKCgtqUpoLmgoKUnIKigpSUgpSCABQqoKKgoqCioOyCgoLcgoKC3IKCgpzUlKaCgqKUgoKCgriYxoKClLimgqaC2LK4pgANHJKCgpSUlAAFEAAQItyUlIKmpoKUgpSUyoKUgoKClLSqou6CgoKUgpSCgpS4lIKCgpSUlIKAgqSAgraAgqSAgraAgqSAgraAgqSAggASCoIABBLcgqaClILKgtyC3ILcgqaCgpSCkoLKgqaCgpQAChaClLKSpgAcBIKCgoKmgoKCpoKCgoKClIKUpsKCgpSUgoKUgoKClKaCuIKCgoK4ppLigpKCgoKkgqa4pKaClAAJFO6ClIKigs6mpoKCgoKCgqaCgoKCgoKCpoKCpoKCgoKCgpSCgpKUgriSypQACBCUgpSCgpSqgqaCgoKClIKygoKUyoKUkoIAESSygoKSgoKClIKUkqaCpqaCgoKCpgAIEuKClIKCkoK4tpTKpoCCtoKCgoKUuIKCgoKUyoIADSaCgpSClIK4goK2goKCgqaUwpSClIKCkoIAAxDUgMqkgIK2goKmgoKUgpSSlIKUgoKmkoKCgoKCgpSCpoKCkpSmABIqlIKUgpSCAAgSooKUlOSUgoK4goKUgoKClIKClIKClIKUgpSCuLiCgoKSgoKClIKk6qaCgoKCpoIACAaCgpSCgoKUlIKCtoKUlICCpICCAAoIgoKUgoKClJSCgraCgpSUgIKkgIIACAiUgoKC", "61-66:1;466-468:1;498-516:1;503-503:1.1;504-504:1.2;518-524:2;578-590:1;654-664:1;714-720:1;806-814:1;868-870:1;874-883:2;887-890:3;894-897:4;901-904:5;908-920:6;924-934:7;948-950:8;967-978:1;980-1013:2;991-997:2.1;1015-1122:3;1016-1121:3.1;1017-1035:3.1.1;1023-1026:3.1.1.1;1027-1029:3.1.1.2;1063-1065:3.1.2;1118-1120:3.1.3;1126-1368:4;1159-1213:4.1;1192-1210:4.1.1;1231-1325:4.2;1237-1241:4.2.1;1243-1255:4.2.2;1319-1324:4.2.3;1327-1367:4.3;1335-1339:4.3.1;1370-1428:5;1386-1400:5.1;1492-1505:1;1533-1533:1;1562-1562:1", "", "", "1149:29", "1530:80,1531:17,1632:80,1633:17")]
[assembly: GoPositionMap("runtime/mfinal_test.go", "mfinal_test.cs", "ABIkABIMgoKSgpSmABMIoqKiouyCgriygqiKgoKClIKCAAkUgoKCooKCooKClIKUlIKUgoKm2JKEtoKCgoKClIKClILcgoKCggANGqKUgoKCgpSCpuqSgpSmlIKQkoKCyoKCgoKCgoKCzJKClJSClJCSgoLMkpKSggAKGIK2goK4goSCgpSCgoKClA==", "26-31:1;37-37:2;37-37:3;38-38:4;38-38:5;39-39:6;39-39:7;40-40:8;40-40:9;41-41:10;41-41:11;46-50:13;46-46:12;55-68:14;84-99:1;87-96:1.1;112-112:1;117-130:1;134-139:1;178-178:1;209-209:1;219-219:1;220-220:2;248-250:1")]
[assembly: GoPositionMap("runtime/mgclimit_test.go", "mgclimit_test.cs", "ABIagqaCgoKCyoKCppaSgpSClILKgoKCgsqClIKUgoLKgpSAggAPHoKCgoK4goK4goKCuIKCgIKkgpSCuIKCgpSClIKUgsqCgoKUgpSClIK4goKAgqSClIK4goKClIKUgIKkgriCgoKUgpSAgqSCuIKClIKUgIKkgriCgoKUgpSAgqSCAAcQgoKUgpSAgqSCuKY=", "18-22:1;26-29:2")]
[assembly: GoPositionMap("runtime/mgcpacer_test.go", "mgcpacer_test.cs", "ABwggpSCAA8ggpSmggASKIKmgqYAEiiCpoKmABAkgqaCABAkgqaCABAkgqaCABIogoK4AAcQ7oIAESaCuIIAECSCuIIAESaCyqaCABEmgri4lLiUggARJoK4uJS4lIIAESaCpqaUuJSCABQsgoKUlKaCABEmgoKUlKaCABEmgqaCpri4ABAkgoKCpqaCpri4ABAkgpSCpqa4ggAQJIKClKa4ggAJFpKUgoKCgoKWqIKClJSCgoKCpoKClIKCgoKUgoKmlKoAJk6CgoK4gqbKgoKmgrgACBKCgrgACBKCppSUABg4ggAQEoKmgpSCpILGgraClIKUgrgAGDaCpoKmgqaCpoKCpoKCggAHEpIAAhLCgoKClIK8ooKCgoKClLyigoKCgpS8ooK+ooKCgoKUvKKuooKCvMKSgoKUvKKCgoKUvKKuoq6igoKCgoKUuIKCgpSClJSmgoKCgoKClIKmgpSClIKCgqaCgqaCgpSClKaCgpSClIKUgpSClIKClII=", "35-45:1;60-73:2;88-101:3;116-124:4;139-147:5;162-170:6;187-212:7;228-237:8;252-261:9;277-290:10;306-327:11;343-364:12;380-399:13;418-431:14;447-460:15;476-495:16;510-534:17;549-567:18;582-597:19;606-755:20;630-650:20.1;881-883:1;892-898:1;905-912:1;919-925:1;932-934:1;941-947:1;953-955:1;961-964:1;970-976:1;982-988:1;994-996:1;1002-1004:1;1010-1018:1", "", "727=HeapMarked/1/2/2,HeapMarked/2/2/3,Triggered/1/1/4,HeapLive/1/1/5,HeapGoal/1/1/6;770=min/1/4/1,Invoke/1/5/1,min/2/4/2,Invoke/2/5/2,min/3/4/3,Invoke/3/5/3,limit/1/1/4,Invoke/4/5/4,quantize/1/1/5,min/4/4/5,Invoke/5/5/5")]
[assembly: GoPositionMap("runtime/mgcscavenge_test.go", "mgcscavenge_test.cs", "ABUoooKCppSUgpSUlKaCgoKUgoKCgoK4lJKCgoKCpoIAEiaClJSUuIK4gqYAHQyCAAgchJIACBKCgsrc7tzcgtzuAAcQ3ILcAAcQgoLuhJLc7gAHEJSCgtyU7tyCAAgS7rKSgoKCggAVDpKClIiClABu6gGCABImspKClIKCpoKUguimvIKSgpaSgoKUkoKClIKCgpSUgoKUlKqCpoKmgoKCyqaCgoKmuIKCpriCgoKmAAgSgoKCgoKmpgAYBroADSiypsqCgoKClKaSlIKUkpSCgpSClIKUlJKUlJgAIxym3Kbcptym3KbcpoKC7qaC7qaC7oK4gu6CptyCpoLugqaCyoLopoLcpoK6sqKCgoKCgpSigoKCppKCgoKClJSSgoKClPiCgoKmgriihsyCggAIDoKUgqaCloKCgoaigoI=", "41-55:1;56-63:2;288-295:1;449-462:1;469-471:1;482-485:2;486-497:3;498-503:4;504-506:5;509-522:6;601-646:1;619-624:1.1;625-639:1.2;640-644:1.3;657-657:2;658-658:3;662-664:4;665-667:5;671-673:6;674-676:7;680-682:8;683-685:9;689-691:10;692-694:11;698-700:12;701-703:13;707-709:14;710-715:15;719-721:16;722-726:17;730-732:18;733-737:19;741-745:20;746-750:21;754-757:22;758-760:23;764-767:24;768-772:25;776-779:26;780-784:27;791-793:28;794-797:29;801-803:30;804-807:31;812-819:32;820-825:33;827-835:34;836-843:35;858-860:1;861-863:2;869-899:3;884-886:3.1")]
[assembly: GoPositionMap("runtime/minmax_test.go", "minmax_test.cs", "AA0egoKCgsYAChaUgqaCgoCCpICCtoKAgqSAgtqCgoCCpICCtoKAgqSAggAFEgAIAoKCgqaAgqSAgraAgqSAguyCgtaSgpSSgIKkgILIgoKCgoKmooKCgsqigoKC", "114-121:1")]
[assembly: GoPositionMap("runtime/mpagealloc_test.go", "mpagealloc_test.cs", "AA8clIKCgpSCppSCgpSClIKUggAODIKClACNAvYBggAQFrK2goKUgpSCpoKUgoKCuIKCgoKUgoKmABoIgoKUAOUB3gOCAA8gAA8gABImACRKABgyggAQIoKCABU68gAvYrKSgpSCgoKUgqaClIK4goKUgpSCgpSCpoKCgoLKgILIgoKCgoKCgoKUpoKmggAQCIKClACxAfAChJIADRwADh6ykoKUgpSClIIADgiCgpQAGUSykoKUgoKCpqY=", "184-219:1;680-697:1;706-748:1;973-984:1;1027-1040:1", "", "330=PageBase/1/4/6,PageBase/2/4/6,MakeAddrRange/1/2/6,PageBase/3/4/7,PageBase/4/4/7,MakeAddrRange/2/2/7;649=PageBase/1/3/8,PageBase/2/3/9,PageBase/3/3/10;665=PageBase/1/3/8,PageBase/2/3/9,PageBase/3/3/10;681=PageBase/1/1/10;700=PageBase/1/2/22,PageBase/2/2/24;737=PageBase/1/1/12;782=PageBase/1/4/10,PageBase/2/4/11,PageBase/3/4/12,PageBase/4/4/13;812=PageBase/1/3/26,PageBase/2/3/34,PageBase/3/3/40;1137=PageBase/1/3/6,PageBase/2/3/7,PageBase/3/3/8;1151=PageBase/1/3/6,PageBase/2/3/7,PageBase/3/3/8")]
[assembly: GoPositionMap("runtime/mpagecache_test.go", "mpagecache_test.cs", "ABAcsoKUgpSCAA4IgoIAgQGUArKSgoKCgpSC7oKClIKCkoKCgpSUgoK4gpSUpKamgqaCgoK4traCpoKmpqaUpoKmABMIgoKUADR4ggAQIgAUKgARJILKgoIAEyiykoKUgoKCpoKUgg==", "167-178:1;186-206:1;207-237:2;409-423:1", "", "241=Invoke/1/1/1;245=Invoke/1/1/1;350=PageBase/1/4/8,NewPageCache/1/4/8,PageBase/2/4/9,NewPageCache/2/4/9,PageBase/3/4/10,NewPageCache/3/4/10,PageBase/4/4/11,NewPageCache/4/4/11;367=PageBase/1/1/10,NewPageCache/1/1/10;388=PageBase/1/2/8,NewPageCache/1/2/8,PageBase/2/2/9,NewPageCache/2/2/9;414=PageBase/1/2/10,NewPageCache/1/3/10,PageBase/2/2/11,NewPageCache/2/3/11,NewPageCache/3/3/12")]
[assembly: GoPositionMap("runtime/mpallocbits_test.go", "mpallocbits_test.cs", "AA8gooKCgoKCgpSUqqKCgpQAEgyygpSSgoKUkoKClIKSgoKUkoKCgpSSgoKCgoKCgpSUkoKCgoKCppKCgpS6soK8ooKUgpSCABMIggAkWoIADyAAEiaykoKCggAGEqKClIKmABoKkoKK3Nzc3ILc3O7c3LKSpoKC3pIADyCCgoKUkoKCABQOkgA6ggGEksrK3NzuspKCgoKClIKmggATDJIAEC6C3MrcspKCgoKUgoLKgoKCgoKCpoKUgpSCgoKCgoKCpoIADh6mgoKCgg==", "44-46:1;47-51:2;52-56:3;58-62:4;63-68:5;69-78:6;79-88:7;90-96:8;203-210:1;293-301:1;328-333:1;437-450:1;498-507:1;512-519:1;557-561:1", "", "294=PackPallocSum/1/1/3;300=PackPallocSum/1/1/3;306=PackPallocSum/1/1/3;312=PackPallocSum/1/1/3;319=PackPallocSum/1/1/3;325=PackPallocSum/1/1/3;331=PackPallocSum/1/1/3;338=PackPallocSum/1/1/3")]
[assembly: GoPositionMap("runtime/mranges_test.go", "mranges_test.cs", "ABEYsoKCgpSCgoKCgoKmgrqUgqaCuIK4gpSClIKCuIKmgrqCuoLMgsyCuoKCgoKCqJKCgoKCAAoIgoKClgCKAaICspKCgoI=", "267-273:1", "", "37=Base/1/2/1,Limit/1/2/1,Base/2/2/2,Limit/2/2/2;74=MakeAddrRange/1/1/1;79=MakeAddrRange/1/1/1;84=MakeAddrRange/1/2/1,MakeAddrRange/2/2/2;90=MakeAddrRange/1/2/1,MakeAddrRange/2/2/2;96=MakeAddrRange/1/1/1")]
[assembly: GoPositionMap("runtime/netpoll_os_test.go", "netpoll_os_test.cs", "AA8egqaigoKCgoKCuII=", "24-27:1")]
[assembly: GoPositionMap("runtime/norace_test.go", "norace_test.cs", "AA4ikqaCpoKmgqaigoKCgoKCgpSU", "35-46:1")]
[assembly: GoPositionMap("runtime/panic_test.go", "panic_test.cs", "ABAesgAVMrKCkoKC", "43-48:1")]
[assembly: GoPositionMap("runtime/panicnil_test.go", "panicnil_test.cs", "ABwcgoKUgoKUgoL4goKCgpSSgoKCgpSCgoKCpoK4", "15-17:1;18-21:2;22-25:3;34-52:1", "", "", "", "54:49,55:9")]
[assembly: GoPositionMap("runtime/pinner_test.go", "pinner_test.cs", "ABs6goKAkoCmooKUxIKCgqaC9IKCgoKClIKClIKUgoL4goKCgpKUgoKCgrS0pIKCgrS0+IKCgoKCgpSClIKUgpSCgpSCuIKCgoKClIKClIKUgoKUgpSCgpSClIKClIK4goKCgoKClJSCgoKCgoKClIKCgoKCgoKCgoKUgqaCgoKUgvqCgoKCgoKUgpSCgoKUgpSmgoKCgoKClIKCgoKCgoKCgoKCpoKCgtaCgpKCgoKCkpSCgoKUgoK0tKSmgoKCgoKCgoKUgoKCgoKCgoKUgoKCgoKSgoKCgoKUgoKCgoKCgoKCgpSCgoKCgoKClIKCgoKCgoKClIKCgoKCgoKClIKCgoKCgoKCgoKCgoKClKKCgoKUgoKCgpS4ooKCgpSCgoKCgpS4ooKCgpSCgoKClLiigoKCgriigoKCgriigoKCgoK4goKCgoKCyoKCgoKCgsqCgoKCgoKCyqKCgoKCgpSmooKCgriigoKCgpKCpqaigoKSggAIDJKCgoKCgpSCgoI=", "42-46:1;74-76:1;259-262:1;264-266:2;267-271:3;308-311:1;451-458:1;462-469:1;473-481:1;508-512:1;519-523:1", "", "296=Invoke/1/1/3;306=Invoke/1/1/4;352=Invoke/1/1/3", "", "49:56,50:9")]
[assembly: GoPositionMap("runtime/print_quoted_test.go", "print_quoted_test.cs", "AA8YggASJJKCgg==", "31-36:1")]
[assembly: GoPositionMap("runtime/print_test.go", "print_test.cs", "AAwaooKClIKCgsqigoKUgoKCyqKCgpSCgoKCyqKCgpSCgoKC", "18-23:1;31-36:1;44-50:1;58-64:1")]
[assembly: GoPositionMap("runtime/proc_test.go", "proc_test.cs", "ACI4lILWAAgIgoKUgpSCgpKClJSSgpSUgoKCgqaCpoKmgoKCooKUgqSCpMiCgqaCgoKSgoKClKbWgpSUgoKCgpS4uIKCgoKUkoKClJSmgqaWpIKCAAgGgpSUgoKClLi4goK4goKCkoKClLiUlIK4lIKCpoKUgpKCkoKClJTKgqaUgoKCkoKClJSCuIKCpoKCgqKC5tyCguaCyoKCpoKCgqKCgoKCAAoIgsqCyoKCgoKUpoKCuIKClIKCgpKCgpSUpoKmgoK4goKCgpSCgoKCgriCgpSC5IKClIKCgviCgoKC+IKCgoIACwiCgoKCpsrKlIK4goKClIIACAqCgpSClKamgoKCxJKCtKaClOyCyILIgoKCgoIAARDigpSUooKUpoKigqSCAAgOgsKClIKUsoKUlIKCgoKCgoKCuIKCgoKCpoK4goKUgoKCgoKUgpSCgpSCuKak2oiypqKClIKCypSmlKSkuIKmgqaClJS4uJSCgpSClIKCgsqCpoKmgqaCpqKCgpKCgpSUgpSCuKKCgoKCgpKCgpSmvKKCgoKCgoLKgqamgoIAAxQACgaClIKCgoKmpqKCgpKCgqbWgoKmggAJFIKCACFEgoKCwoKUgpSClJSylIKUgpSUgoKCyoKCggALGIKClILcoqaCgoKCgqaCgoKCgqamgoKCgpSCgoKCgpSCgoKCgqaCgqaCgoLKgriC1oKCpoKCgoKUgoKCgoKClIKCgoLKggAKBoKCgoKmgoIACAiCgoKCgoKCuIKUgoKmgqaUgoKCggAICoKClIKCgr6ygpSokoKmlIKClKqCgpSCgpKCgpS4gpSUgpSUgqaUgoKmgoKCyoKuwoK4lIKCkoKClLiCgoKCgqQACAiCAAsMooKUuIKmggAJFIIADRIAFCaCpoKmlIKCgoKCuIKCggAKDAAJEIKmgqaUgoKCgoK4goKCAAkIwu4ABxCSgriCgqaCgoKCppSCgoKmAAIaAAoCgoKCgpSUgpSUlIKCpoKmgoCAgICCgpLKkriCgoKUgoLYgoKUgriCtJSmgoKCgvqCpoKCpoKmgoKUggADTAAiAoKCgoKClIKUlJSClIKmgoKCpsqUlIKCgtiCpoKClILKgoKmyqaCpoKmggANFoKClIK4gujmgoKCgg==", "47-52:1;53-58:2;77-90:1;99-107:1;136-144:1;187-194:1;216-228:2;218-226:2.1;239-245:1;259-267:1;289-302:1;332-340:1;361-365:1;454-467:1;507-516:1;520-526:2;527-532:3;656-660:1;682-688:1;704-709:1;722-731:1;757-759:1;769-771:1;792-858:1;831-842:1.1;843-853:1.2;863-868:1;881-883:1;959-979:1;1077-1083:1;1109-1111:1;1133-1137:1;1290-1294:1;1302-1309:2;1310-1317:3;1355-1364:4", "", "891=Invoke/1/1/2", "669:15", "1483:52,1484:9")]
[assembly: GoPositionMap("runtime/profbuf_test.go", "profbuf_test.cs", "ACwmgpSSlIKCgpSCpoKCsoKClJSUgpCkgoKClIKCuIKUsoKCgoKCprKCgoKCprKCgoKmsoKCgqbEgoKCgpSCgpSCpsSCgoKClIKCgoKmsoKCgoKUgoKCpsKCgoKCgoKCgoKCgoKCprKCgoKCuLKCgoKCuLKCgoKCyoKCkoKUlIKCggAOCoKCgpKCgoKClIKCAAQSwqS0tMimAAkUgoKmqKSClIKCgoKmgpSCgg==", "22-24:1;25-33:2;34-47:3;36-44:3.1;46-46:3.2;48-57:4;62-69:5;71-77:6;79-84:7;86-91:8;93-107:9;109-122:10;124-135:11;137-152:12;154-161:13;163-170:14;172-179:15;184-189:1;201-213:1")]
[assembly: GoPositionMap("runtime/rand_test.go", "rand_test.cs", "AA0cgoKkAAkOgoKCyoKCgsqCgoKUkoKCAAcQgpKCgt7GxsSmgoKCpoKCgqaCgoI=", "26-30:1;34-38:1;46-52:1;59-63:1")]
[assembly: GoPositionMap("runtime/runtime-gdb_test.go", "runtime-gdb_test.cs", "ACY60oKktLSClIKmgsa0gsYACgiUgoKUgoKClIKCgriClIKU1oKClIKCgpSClIK8ooKCgpSCggALHAAIAoLKgoKmgoKUgoKUlLSCACxUgoKCgqamgoKYooKCgoKClMqC5oKClABCBqKCpoKCgoKUlIKCgpSUlpKCgoKCuIKClJSCgoKCpsrcqKgAKFSCgoKCppSCgoKmgoCCtoKAgraCgoCEyIKCgIK2goCCtoKAgraCgIIADx6AhsiClIKAgraAgraCgIIAJj6igpTupoKCgpSmgoKClIKCgoK4ggAIEoIAEyiigqaCgoKCpsrG2KS4AAcQgoKCggAaKqKCgoKUgqamgoKClIKCgoK4AAwagoKCgqamAAcQgoIAEyKCgoKClKaCgoKUgoKCgrgACxiCgoKCppSCABgqooKCgpSCpqaCgoKUgoKCgrjugoKCgri4goKCggAbMrKUgoKmgoKUpoKCgpSCgoKCygAJFIKCgoLKyoKCgoI=", "523-526:1", "", "395=GOROOT/1/1/1,Join/1/1/1;406=GOROOT/1/1/1,Join/1/1/1;412=Sprintf/1/2/2,Sprintf/2/2/35,Join/1/1/40;635=GOROOT/1/1/1,Join/1/2/1,Join/2/2/7;769=GOROOT/1/1/1,Join/1/2/1,Join/2/2/11;844=GOROOT/1/1/1,Join/1/2/1,Join/2/2/10;919=GOROOT/1/1/1,Join/1/2/1,Join/2/2/5;1002=GOROOT/1/1/1,Join/1/2/1,Join/2/2/8")]
[assembly: GoPositionMap("runtime/runtime-lldb_test.go", "runtime-lldb_test.cs", "ACkmgoKCgpSUgpSClIKmlIKCgoKClIKCgoKCAGeqAYKClJSUgoKCpoKCgsqCgoKCgqaCgoKmgoKUgoKU")]
[assembly: GoPositionMap("runtime/runtime-seh_windows_test.go", "runtime-seh_windows_test.cs", "ABQigqYACgSCggAIEoKCgpSSAAgagoKCgoKUlILMkoKCgoKmuJSCkoKCgoKUgoKkrLKokoKClIKmgoKCgoKClIK4xqSUgriCgpSCpoKClJSSgpSClIKUgoKUlJKSgpSClIKUlKaCgpSUkoKUgpSCgpQ=", "36-38:1;39-39:2;154-160:1;170-182:1;171-177:1.1;192-198:1", "", "54=FuncPCABIInternal/1/3/5,FuncPCABIInternal/2/3/9,FuncPCABIInternal/3/3/10,GetCallerPC/1/1/11", "", "170:54,171:9,187:60,188:9,189:66,190:13,211:64,212:9")]
[assembly: GoPositionMap("runtime/runtime_test.go", "runtime_test.cs", "AClAlLjKgqaC1qKCgoLcooKCggAIEqKCgoKCgoKC3KKCgoKCgtyigriCgoKmlKKCuIKCgoK4lKKCgoK4lKKCuIKCgqaokgAOIAAXMIKClIKClIKUntKCpoKCAAcQgoKUgoK4goKmprgACBKCgoKCggAhDISKlIqUipaOloa4goKCgriCgoKCgoKm1qKClIKCgriCgoKUgoKCgsqkgoKCgriCgoKCgoLKyoKCgpSCgpSCggAXCoKCkpSCgoKCgpSUpoKCgpSSlJKCuILcgoK4goKCgriCkoKCgpCAgKSmgoKmgoKCgqaCpoKCuIKCgoK4lIKCuIKEgrqCgoKCpqKCAAsIAA4eAAEQgoKCgoKCgoKCgoLKABQGABAgAAEQgoKCgoKSqoKCgoKCgoKUgoKUgoKCgpSC3IKUgoKCgoLKkoKCgu6CgoKUgrimgoKCggASBoKEggAUKgABEIIABxCCgoKCgoKCgoKCpoKC3IKCgoKCxoKkgoKC2oKogoKCgriSlJii", "107-111:1;122-126:1;132-136:1;147-151:1;220-224:1;315-319:1;338-342:1;362-366:1;401-435:1;402-421:1.1;422-434:1.2;425-433:1.2.1;438-441:2;446-449:3;457-457:4;462-465:5;469-472:6;478-481:7;486-489:8;501-507:1;502-506:1.1;549-559:1;593-622:1;638-660:2;670-754:1;671-753:1.1;712-726:1.1.1;733-749:1.1.2;756-762:2;764-764:3;765-774:4", "", "", "", "130:64,131:9,147:68,148:13,159:80,160:13,176:64,177:9,248:55,249:9")]
[assembly: GoPositionMap("runtime/rwmutex_test.go", "rwmutex_test.cs", "ABQogoKClIKmgoKCgoKCgoKmgpSUguiCgpS4uJSCgoKUgoKCgoKUlIKUpoKCgoKClJSClKaChJKCgoKCgoKUgoKmgriCgoKClIKCgoKCgoKCgoLkgoqCgoKCgoKCgsqCgoKCgoKCgoKUgoKClKa4gqaCpoKmgg==", "144-155:1;161-178:1")]
[assembly: GoPositionMap("runtime/sema_test.go", "sema_test.cs", "ABMmwoKCgoIAChaC6IKClIKCgsSCgpSCgoKUgpKcwoKCkoKCpMbKgpKCgpSCgoKC3IKUlNaCgoKClJQADBqCgpSmgoKClJSCyoKClJTcgpSCgg==", "69-79:1;83-90:2;108-146:1;147-168:2")]
[assembly: GoPositionMap("runtime/signal_windows_test.go", "signal_windows_test.cs", "ACoogoKUgpSCgoKCgqaCgoKCuIKCgoK4goKClIKCpqaCgoKUgoKmlAATBIKCpoKCgoKCpoKCgoK4goKCgriCgoKUgpSUpoKClPSCgoKUgoKUgoKU6qKCpoKCgoK4goKCgoKCgqaWkriClJKCuIK4kpQACgiigpSClIKCgoKCpoKCgoK4goKCgriCgoKCgpSUpoKmgrKCgoKUuIKUgpQAEgSCgpSClIKUgoKUgoKUgoKmgpSUgoKmgoKCuIKCgoKCuIKCgg==", "178-181:1;244-252:1;272-283:1", "", "", "", "230:51,231:9")]
[assembly: GoPositionMap("runtime/sizeof_test.go", "sizeof_test.cs", "ABMgkoKCAAQSgqaCgoKUgoI=")]
[assembly: GoPositionMap("runtime/slice_test.go", "slice_test.cs", "AB4ogoKCgoKykoKCgqaSgoKCppKCgoK6spKCgoKmkoKCgqaSgoKCurKSgoKCppKCgoKmkoKCggAVGIKCgoKCgqaCgoKCpoKCgoKmgoKCgqaCgoKCgqaCgoKCpoKCgoLegoKCgqaCgoKmgoKCpoKCgqaCgoKCpoKCgqaCgoIAEhiCgoKCgpSUgoKClJSCgoKUuLKCgoKCgoLKsoKCgsqygoKCgvqCgoKCgoKCAAcUgoKCkoKC3ILugoKCgtyygoKCgoKCgoKUAAcQgoLWgoKSgriCgoKCgoLogoKCkoKCgpSUkoKCgpQADjYADgKClIKCgoLKgoKCgsqCgoKCyoKCgoLKgoKCgt6ClIKCgoKCyoKCgoKCyoKCgoKCyoKCgoKCyoKCgoKCAAYSsoKClNSCgoKUgpQAEiKCgpQABxCmgoKUgpSCzMKCgpSkgoKClIKUgoIADBoAFCqigoKCgoKUgpSCzLKCgpSkgoKClIKUABIigoKUlKaCgpSClILqgoSCupKCgoKUpqKClLaCgoKUpoKClJSCgsyCgpSCgtykkpKClKaCgoKCgpSClIKUqJKmgoKCgoKUkpSUgpSUgoKCgoKUkpSUgpSokoKClJKCgrimgoKCqJKCgpQ=", "25-48:1;26-32:1.1;33-39:1.2;40-47:1.3;49-72:2;50-56:2.1;57-63:2.2;64-71:2.3;73-95:3;74-80:3.1;81-87:3.2;88-94:3.3;106-112:1;113-119:2;120-126:3;127-133:4;134-157:5;135-141:5.1;142-148:5.2;149-155:5.3;161-166:1;167-172:2;173-178:3;179-184:4;185-205:5;186-191:5.1;192-197:5.2;198-203:5.3;215-221:1;222-228:2;229-235:3;271-278:1;289-294:1;306-312:1;361-368:1;369-376:2;403-451:1;406-413:1.1;415-422:1.2;424-431:1.3;433-440:1.4;442-449:1.5;453-506:2;456-464:2.1;466-474:2.2;476-484:2.3;486-494:2.4;496-504:2.5;558-560:1;627-629:1;682-684:1;744-749:1;765-772:1;786-795:1;791-793:1.1;803-812:1;808-810:1.1;825-831:1", "", "856=Invoke/1/1/7;877=Invoke/1/1/9;895=Invoke/1/1/9;900=Invoke/1/1/2")]
[assembly: GoPositionMap("runtime/softfloat64_test.go", "softfloat64_test.cs", "AA8ekoKCgriCgoKUggArWIKCgqaCgoKCupKokqiSqJKokqiSgqaUqJL6otyCAA8IgoKCgoKClIKCgoKCgoIACAqCgoKCuIKUpKSU5oKCgoK4goKUgpQ=", "16-20:1", "", "31=Copysign/1/1/2,NaN/1/1/5,Inf/1/2/6,Inf/2/2/7")]
[assembly: GoPositionMap("runtime/stack_test.go", "stack_test.cs", "ABsworyClIKCgoKCgpKCkoKClJSCpoLclIKCgoKCgriCgoKUxrKCppaSgoKCgoKCgoKmgoKCgoKCgpaSgoKCgoKCgoKCgoKUgJSCyIKUpsaCgoKewoKClIKCgoKUgqaqwoKCgpSCgoKCuIKCpoKCgoKSgpSmgoKCgpKClKaCgoKCgpKUlIKmgoKCgoKUlIK8wpSClIKCpoKCAAQU4oKCgoLKgoKSlIKClLKssoKCgoLKgoKSgoKUlIKAkpb+AAUQ5IKClAAHEIKasoKSgoKSkoKCkpKClKampoKCgsiUgpSmlIKUgtyCgpSokoKClIKmgraCgoKUpobKgoKCgoKUgoKUgqaClILKgoKCgoK4goKCgoK43IKCpoKmooKCkoKClLiigpSCpqKCgpKClLiCgpSmooKCkoKUuIKClKaCgoKCgoKCgoKCgoKCgoKCgoKCgoIABxKygpSCgqaigoKSgoKUuKSSgoKmgoKSgoLKooiygpSClNqCgoKUpoKCpoKCppSUgpSUkriCgpSCgoKCgpSCAAgKgoKUgoL4isKCgoKClIKCgqaCgriCAA8MgpSApJSCkAAICKaCgoKClIKCgoKSgoKUgqaUgoKCgoKClIKCgqaCptyCgoKClILogoLKgqaSgoKCgoKktKSCpoIADQiCgoKUgoKCgqaCgriCgoK4gJK2gJK2gJIACQySgoK4goKClIKCgpSCgpKCgqamgrqSgpSUgoLKgpSCpoKCqPSC1qSClIKCvrKu4oKUgg==", "40-51:1;42-48:1.1;90-95:1;101-106:2;115-120:3;127-136:4;190-197:1;193-196:1.1;201-208:2;204-207:2.1;212-221:3;214-220:3.1;216-218:3.1.1;227-233:1;247-251:1;276-278:1;302-308:1;310-310:2;331-336:1;351-368:1;354-367:1.1;355-365:1.1.1;358-364:1.1.1.1;359-362:1.1.1.1.1;375-380:1;381-383:2;384-391:3;417-417:1;484-488:1;496-500:1;516-519:1;534-537:1;591-595:1;610-614:1;701-717:1;726-729:1;728-728:1.1;730-734:2;733-733:2.1;740-762:1;741-760:1.1;763-776:2;764-774:2.1;887-894:1;909-911:1;915-917:2;918-920:3", "", "", "151:25", "268:49,269:9,299:55,300:9,329:54,330:9,363:57,364:9,384:53,385:9,390:65,391:17,396:77,397:25,413:48,417:9,419:48,420:9,521:50,522:9,769:110,770:9,828:63,829:13,852:105,853:13,1029:61,1030:17,1035:57,1036:13,1038:57,1039:13")]
[assembly: GoPositionMap("runtime/start_line_amd64_test.go", "start_line_amd64_test.cs", "AAwespSCgoI=")]
[assembly: GoPositionMap("runtime/start_line_test.go", "start_line_test.cs", "ABAq4qaCqJSm3qaCpoLKlIamgoIACQimlAAgSrKSgoLekoKCgqaCpIKCpg==", "57-59:1;64-66:1;112-117:1", "", "62=Invoke/1/1/2")]
[assembly: GoPositionMap("runtime/string_test.go", "string_test.cs", "ABYmooKSgoIACAqigoKCggAJCqKCgoKCAAgKooKCgoLKooKClJKCgqamooKClJKCgqamopKC3IKCgoKCpugADxCUgrKSgsqCspKCgoKUyoKykoIADw6CgrKSgtyCspKC3IKykoIAChCigoKCgoLKgsqCgoKCgqaCgoIACAqCgoSCAAgIgoKCkoKmgriCgoKSgpSClIKUlJSUlJSmgriUgoKSgqaCuJSCgpKCpoL4goKCpoK4lIKClICCuJKClIKAgsiCgoKCgoKmgriCgoKCgriCuIKCgqamgoKCpua4goKClIKCAAkIggBt5AGCgg==", "99-103:1;118-126:1;120-124:1.1;127-139:2;129-137:2.1;140-148:3;142-146:3.1;152-161:1;154-159:1.1;162-171:2;164-169:2.1;172-181:3;174-179:3.1;229-233:1;242-264:1;274-278:1;288-292:1;332-338:1;346-352:1", "", "307=Repeat/3/4/1,Repeat/4/4/1")]
[assembly: GoPositionMap("runtime/symtab_test.go", "symtab_test.cs", "AA0cgoKCgpKClJSSppzCAAoIkoKCgozcgoK4lIKA5AAPHri43KaSAAcSgoKCAAgGgoIAIEqC3IKCgqaClLiUAAIQ9oKmgoKmAAYyABYCpoKCyoKUyoKCgtyCgoIADQiCgoKUgpKCgoK4koKCgriSgoKC", "18-23:1;24-26:2;161-165:1;261-268:1;269-276:2;277-284:3", "", "53=HasSuffix/1/3/1,Name/1/2/2,HasSuffix/2/3/2,Name/2/2/3,HasSuffix/3/3/3,Entry/1/1/5;54=Entry/1/1/1,Name/1/1/1;77=lineNumber/1/6/4,lineNumber/2/6/4,lineNumber/3/6/7,lineNumber/4/6/8,lineNumber/5/6/11,lineNumber/6/6/12;93=lineNumber/2/4/1,lineNumber/3/4/1,lineNumber/4/4/2;97=lineNumber/2/4/1,lineNumber/3/4/1,lineNumber/4/4/2;101=lineNumber/1/4/1,lineNumber/2/4/2,lineNumber/3/4/3,lineNumber/4/4/4;107=lineNumber/2/3/1,lineNumber/3/3/2;112=lineNumber/2/3/1,lineNumber/3/3/2", "", "26:50,27:13,175:47,176:9")]
[assembly: GoPositionMap("runtime/synctest_test.go", "synctest_test.cs", "ABEagoKCguyihg==")]
[assembly: GoPositionMap("runtime/syscall_test.go", "syscall_test.cs", "ABMagoKUlIKCpoKC")]
[assembly: GoPositionMap("runtime/syscall_windows_test.go", "syscall_windows_test.cs", "ACZCgoKClKaigoKUAA4GgoiCuIgAFwiEAA8mAAAclIKCgoKClNyCuIIACwiCgoK4ggANCIKCgoKSgpSCgpSClIKClIK4ooLosoKCkoKCxIKCgJKCuIL2goKUgpSCgoKUgpSCpoCS5pSClIKCgpSClIKmgJKmlIK4goKSgqaSgoKCAAsMgpSGgoKUgpSktLS2goKClIKUAAsMgoKClIKClAAIBqaCgoKUgoKCgqaCgpSmAAkQgpSCgpSC/AAQVoK6kqiSqJKokqiSqJKokqiSqJKokqiSqJKokqiSAAIS4oLcABEkgoKUAA8QgoKClKSIgoKUlIKCgoKCgoKCgpSmAA0egoKUlIKUsoKCgpKyooKUooKmlAAbBIKCgoKCgpQAAB7KgoKClIKCAAkIgoKCAAoGgoKUgoKUggAJCIKCggAKCIKCgoKCgpSCgpSCpoKCAAgIgoKUgoKClJLcgoK4ooKCgoKClJSCACQGgoKmAAAalIKCgpSCgoKCgpSUgqSUgoKYAAQSgrKClIKUlIKAgqSCpoKCgoKCgoKCgoKUlOqUgoKClIKCgoKClJSCpKaCgpQAEwiCgpSCpgAAFpSCgoKUgoKCgoKUlIKklMyClAAeBIKClIKmAAAklIKCgpSCgoKCgpSUgqSUzIKCppTMgoKUlIKCgryigpSCgoKCqAAWBoKCgoKUgoKUlIQAABSCgoKClIKCgqaCgpSUgoKUAAwGgpSSpqS0gpSmqoKClIKCgoKCgoKClJKCgoKmgoK4ooKCuIKClJSSgoKmgoKmgoKUgoKUgpQAFQaSgqaUAAASgoKClIKCgoKClJSCgty4goKClMqCgoKCAAoQwoKmgoKmlIKCgoKClJSCpIKClIKClIKClJSmgqiClIKWgoKClKaCgoKUpqKCgoKClJKCgqaCgoKUuKKCgoKUgoKUgoKCgoK4goKUgpS4ooKCgqKCgqaCgriigviilIKCgqaCgoKCgqaCgoKCgg==", "143-153:1;179-179:1;196-207:1;208-208:2;217-228:1;229-229:2;242-246:1;247-254:2;260-262:1;567-581:1;572-575:1.1;576-579:1.2;589-592:1;696-703:1;747-750:1;763-766:2;782-825:1;1061-1072:1;1074-1079:2;1202-1207:1;1252-1257:1;1277-1285:1;1301-1306:1", "", "414=Join/1/2/5,Join/2/2/5;944=Join/1/2/3,Join/2/2/3;1029=Float64bits/1/2/2,Float32bits/1/1/3,Float64bits/2/2/4;1099=Float64bits/1/2/2,Float32bits/1/1/3,Float64bits/2/2/4;1111=Float64bits/1/2/2,Float32bits/1/1/3,Float64bits/2/2/4", "217:17,590:17,644:25,894:17,969:25,1025:17,1095:17,1413:17", "251:59,252:9,278:53,279:9,1253:46,1254:9,1268:46,1269:9")]
[assembly: GoPositionMap("runtime/time_test.go", "time_test.cs", "ABwmgoLKlJSCgqaSgoKUgoKmgpSCgpSCgqaCggAHEoIAEhKigoKClIKClIKCgoKCgoKUAAkGuJSSgoKCgpSCgoKCgoKUgsqC", "106-125:1")]
[assembly: GoPositionMap("runtime/trace2map_test.go", "trace2map_test.cs", "AA4cgriCAAcQgoKClIKmgoKClIKmuIKUgoKCkpSCAAkQgoKCgpSUgoKClIKmlII=", "56-85:1")]
[assembly: GoPositionMap("runtime/traceback_system_test.go", "traceback_system_test.cs", "ACA2tIKClJSUqrSCgpSUlKaCpoKmgqaCqKKCqLiigqi4lJKCgsamgsqCpqIAChgACQKCgqYAJEiypIKClIKCkoKCgoKmgriCgriCggANIAAZHIKCgoKClIKClJTKgoKClKYABxSCpoKCgpS4goSUgqa4griCAAgSgoKCgqa4gu6CgqYAIkaCpqaCgqYAAxLipoKqpKSCgoKCgoKClIKCgpSCpqaCpg==", "33-36:1;48-51:1;169-200:1;228-242:1;246-252:2", "", "314=Contains/1/1/1")]
[assembly: GoPositionMap("runtime/traceback_test.go", "traceback_test.cs", "AD44koKSpoKUgpSCgpSUgoKCgoKmgoLKpIKmpIKmpIKmtoIABxKkgqiSlIKUgqiSgoKUuIKUlIKUgoLMkoKC2oKokgACFPKUggAKCsqCgqaCgoKmgoKCgpSClIKClJSCgoKClIKClJSUgpSCgoKClIIABRKyppS0tLS0tLaClIKUpoKUgpSUgpSCACQGgoKUgqaClKYAFj6CAD2EAYIACRSCAAkUggAJFIIAChaC3IKCgoLMkoKUlKjIgpSUqtKClJSosoKClKi6goKUqJKClJSokoKUlKiygpSUqLKClJSosoKUlKiygpSUABUusoKUlKiygpSUqLKClJSosoKUlK7ygpSClJSu1AACEuKClIKUAAIS4oKCgpSClIKUAAIS4oIABRCypoKCgoKCgsqCgoKUggAbLOaCgpKClKSClIKCgpSCgoKCgoKCgoKUgsa0tIK0goKClILGgpKCtrqigoKUqJKmguySpoL2goKUggAYMoKCgoKClIIACQqCgqaCgoIAIgiCggARJJKSgqaCgriCgpSUggAKCoKCgpKCpoKCuIKClJSC", "30-59:1;61-65:2;67-71:3;73-77:4;79-84:5;111-114:1;174-225:1;280-287:1;295-295:2;300-305:3;309-309:4;314-314:5;319-326:6;333-333:7;338-338:8;343-343:9;348-348:10;353-353:11;358-358:12;363-363:13;368-368:14;373-373:15;378-378:16;386-389:17;397-400:18;408-411:19;419-422:20;431-434:21;709-721:1;749-752:1;753-762:2;849-849:1;859-859:2;908-928:1;909-918:1.1;935-944:1", "854=runtime_test.testTracebackGenericTyp[...].M", "382=Invoke/1/4/101,Invoke/2/4/112,Invoke/3/4/123,Invoke/4/4/134,Sprintf/1/1/147", "", "152:48,153:9")]
[assembly: GoPositionMap("runtime/tracestack_test.go", "tracestack_test.cs", "AA4agoKCyoKClIKCgoKygqKClJSUgriCgg==", "15-17:1;29-36:1;31-34:1.1")]
[assembly: GoPositionMap("runtime/unsafepoint_test.go", "unsafepoint_test.cs", "ABMoogAMCoKC1trugoKClJaSgoKCgqKCgoKClIKUgoKUgsqCgoKCuIK4pKaUpsaClILagpSC")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.runtime_test_package;
using ast = global::go.go.ast_package;
using syscall = global::go.syscall_package;
using testing = global::go.testing_package;
using Δio = global::go.io_package;
using ꓸꓸꓸfloat64Stream = variadic<runtime_test_package.float64Stream>;

[GoPackage("runtime_test")]
public static partial class runtime_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface TestMapInterfaceKey_GrabBag_i1 {}
    internal partial interface locker2 {}
    internal partial interface mapBenchmarkElemType<ΔT> {}
    internal partial interface mapBenchmarkKeyType<ΔT> {}
    [GoLocalName("T")] internal partial struct BenchmarkAddCleanupAndStop_T {}
    [GoLocalName("T")] internal partial struct BenchmarkAllocation_T {}
    [GoLocalName("obj")] internal partial struct BenchmarkBulkWriteBarrier_obj {}
    [GoLocalName("Empty")] internal partial struct BenchmarkChanSem_Empty {}
    internal partial struct BenchmarkIssue18740_benchmarks {}
    [GoValueClone("p")] internal partial struct BenchmarkMallocTypeInfo16_type {}
    [GoValueClone("p")] internal partial struct BenchmarkMallocTypeInfo32_type {}
    [GoValueClone("p")] internal partial struct BenchmarkMallocTypeInfo8_type {}
    [GoLocalName("stringarray")] internal partial struct BenchmarkMapStringConversion_stringarray {}
    [GoLocalName("stringstruct")] internal partial struct BenchmarkMapStringConversion_stringstruct {}
    [GoLocalName("RunData")] internal partial struct BenchmarkMemclrRange_RunData {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize1024_T {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize112_T {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize128_T {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize192_T {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize248_T {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize256_T {}
    [GoLocalName("T")] [GoValueClone("x")] internal partial struct BenchmarkMemmoveKnownSize512_T {}
    internal partial struct BenchmarkMutexCapture_state {}
    internal partial struct BenchmarkMutexContention_state {}
    internal partial struct BenchmarkMutexHandoff_state {}
    [GoLocalName("PaddedRWMutex")] [GoValueClone("pad")] internal partial struct BenchmarkRWMutexUncontended_PaddedRWMutex {}
    [GoLocalName("node")] internal partial struct BenchmarkWriteBarrier_node {}
    [GoLocalName("OSVersionInfoEx")] [GoValueClone("CSDVersion")] internal partial struct Test64BitReturnStdCall_OSVersionInfoEx {}
    [GoLocalName("testt")] internal partial struct TestAddrRangesFindSucc_testt {}
    [GoLocalName("I")] internal partial struct TestAppendGeneric_I {}
    [GoLocalName("key")] internal partial struct TestArrayHash_key {}
    [GoLocalName("mt")] internal partial struct TestChanSendInterface_mt {}
    internal partial struct TestCheckPtr2_testCases {}
    internal partial struct TestCheckPtr_testCases {}
    [GoLocalName("T")] internal partial struct TestCleanupAfterFinalizer_T {}
    [GoLocalName("T")] internal partial struct TestCleanupInteriorPointer_T {}
    [GoLocalName("T")] internal partial struct TestCleanupLost_T {}
    [GoLocalName("T")] internal partial struct TestCleanupMultiple_T {}
    [GoLocalName("T")] internal partial struct TestCleanupPointerEqualsArg_T {}
    [GoLocalName("T")] internal partial struct TestCleanupStopAfterCleanupRuns_T {}
    [GoLocalName("T")] internal partial struct TestCleanupStopMultiple_T {}
    [GoLocalName("T")] internal partial struct TestCleanupStop_T {}
    [GoLocalName("T")] internal partial struct TestCleanupStopinterleavedMultiple_T {}
    [GoLocalName("T")] internal partial struct TestCleanupUnreachableClosure_T {}
    [GoLocalName("T")] internal partial struct TestCleanupUnreachablePointer_T {}
    [GoLocalName("Z")] internal partial struct TestCleanupZeroSizedStruct_Z {}
    [GoLocalName("T")] internal partial struct TestCleanup_T {}
    [GoLocalName("T")] internal partial struct TestDeferKeepAlive_T {}
    internal partial struct TestExitHooks_scenarios {}
    internal partial struct TestFinalizerRegisterABI_tests {}
    [GoLocalName("T")] internal partial struct TestFinalizerType_T {}
    internal partial struct TestFinalizerType_type {}
    [GoLocalName("Z")] internal partial struct TestFinalizerZeroSizedStruct_Z {}
    internal partial struct TestFreegc_tests {}
    [GoLocalName("X")] [GoValueClone("buf")] internal partial struct TestGcArraySlice_X {}
    [GoLocalName("T")] internal partial struct TestGcDeepNesting_T {}
    [GoLocalName("T")] [GoValueClone("a")] internal partial struct TestGcMapIndirection_T {}
    [GoLocalName("X")] internal partial struct TestGcRescan_X {}
    [GoLocalName("Y")] internal partial struct TestGcRescan_Y {}
    [GoLocalName("testCase")] internal partial struct TestGoroutineLeakProfile_testCase {}
    [GoValueClone("y")] internal partial struct TestHugeGCInfo_type {}
    [GoValueClone("y")] internal partial struct TestHugeGCInfo_typeᴛ1 {}
    internal partial struct TestLineNumber_type {}
    [GoLocalName("test")] internal partial struct TestMallocBitsPopcntRange_test {}
    [GoLocalName("testCase")] internal partial struct TestMallocBitsPopcntRange_testCase {}
    [GoLocalName("T")] internal partial struct TestMapHugeZero_T {}
    [GoLocalName("GrabBag")] [GoValueClone("a")] internal partial struct TestMapInterfaceKey_GrabBag {}
    [GoLocalName("T")] internal partial struct TestMapLargeKeyNoPointer_T {}
    [GoLocalName("T")] internal partial struct TestMapLargeValNoPointer_T {}
    [GoLocalName("hit")] internal partial struct TestPageAllocAllocAndFree_hit {}
    internal partial struct TestPageAllocAllocAndFree_tests {}
    [GoLocalName("test")] internal partial struct TestPageAllocAllocToCache_test {}
    [GoLocalName("hit")] internal partial struct TestPageAllocAlloc_hit {}
    [GoLocalName("test")] internal partial struct TestPageAllocAlloc_test {}
    [GoLocalName("test")] internal partial struct TestPageAllocFree_test {}
    [GoLocalName("test")] internal partial struct TestPageAllocGrow_test {}
    [GoLocalName("setup")] internal partial struct TestPageAllocScavenge_setup {}
    [GoLocalName("test")] internal partial struct TestPageAllocScavenge_test {}
    [GoLocalName("hit")] internal partial struct TestPageCacheAlloc_hit {}
    internal partial struct TestPageCacheAlloc_tests {}
    [GoLocalName("test")] internal partial struct TestPallocBitsAlloc_test {}
    [GoLocalName("test")] internal partial struct TestPallocBitsFree_test {}
    [GoLocalName("test")] internal partial struct TestPallocBitsSummarize_test {}
    [GoLocalName("test")] internal partial struct TestPallocDataFindScavengeCandidate_test {}
    internal partial struct TestPanicWhilePanicking_tests {}
    internal partial struct TestPanicWithDirectlyPrintableCustomTypes_tests {}
    internal partial struct TestParseByteCount_type {}
    internal partial struct TestPrintQuoted_type {}
    internal partial struct TestReadMetricsConsistency_cpu {}
    internal partial struct TestReadMetricsConsistency_gc {}
    internal partial struct TestReadMetricsConsistency_objects {}
    internal partial struct TestReadMetricsConsistency_totalVirtual {}
    [GoLocalName("Wndclassex")] internal partial struct TestRegisterClass_Wndclassex {}
    [GoLocalName("result")] internal partial struct TestReturnAfterStackGrowInCallback_result {}
    internal partial struct TestRuntimeLockMetricsAndProfile_type {}
    [GoLocalName("testCase")] internal partial struct TestScavengeIndex_testCase {}
    internal partial struct TestSchedPauseMetrics_tests {}
    internal partial struct TestSehLookupFunctionEntry_tests {}
    internal partial struct TestSizeof_type {}
    internal partial struct TestStartLine_testCases {}
    [GoLocalName("Rect")] internal partial struct TestStdCall_Rect {}
    [GoLocalName("key")] internal partial struct TestStructHash_key {}
    [GoValueClone("x")] internal partial struct TestTracebackArgs_b {}
    internal partial struct TestTracebackArgs_tests {}
    [GoValueClone("z")] internal partial struct TestTracebackArgs_x {}
    internal partial struct TestTracebackGeneric_tests {}
    internal partial struct TestTracebackGoroutineLabels_type {}
    internal partial struct TestTracebackSystem_tests {}
    [GoLocalName("T1")] internal partial struct TestTrailingZero_T1 {}
    [GoLocalName("T2")] internal partial struct TestTrailingZero_T2 {}
    [GoLocalName("T3")] [GoValueClone("z")] internal partial struct TestTrailingZero_T3 {}
    [GoLocalName("T4")] internal partial struct TestTrailingZero_T4 {}
    [GoLocalName("T5")] internal partial struct TestTrailingZero_T5 {}
    [GoLocalName("T")] internal partial struct TestWeakToStrongMarkTermination_T {}
    internal partial struct TestZeroConvT2x_tests {}
    [GoValueClone("x")] internal partial struct acLink {}
    [GoLocalName("node")] [GoValueClone("children")] internal partial struct applyGCLoad_node {}
    internal partial struct bigBuf {}
    internal partial struct bigStruct {}
    internal partial struct bigType {}
    internal partial struct bigValue {}
    internal partial struct buildexe {}
    internal partial struct canString {}
    internal partial struct cbDLL {}
    internal partial struct cbFunc {}
    internal partial struct chunk {}
    internal partial struct compLitᴛ1 {}
    internal partial struct containsBigStruct {}
    internal partial struct contentionWorker {}
    [GoLocalName("async")] internal partial struct doRequest_async {}
    internal partial struct empty {}
    internal partial struct fInter {}
    internal partial struct fakeTimeFrame {}
    internal partial struct foo {}
    internal partial struct gcCycle {}
    internal partial struct gcCycleResult {}
    internal partial struct gcExecTest {}
    internal partial struct globstructᴛ1 {}
    internal partial struct goroutineState {}
    internal partial struct largePointer {}
    internal partial struct largeScalar {}
    internal partial struct listedVal {}
    internal partial struct listedValManual {}
    internal partial struct listedValNIH {}
    internal partial struct mediumPointerEven {}
    internal partial struct mediumPointerOdd {}
    internal partial struct mediumScalarEven {}
    internal partial struct mediumScalarOdd {}
    internal partial struct mediumType {}
    internal partial struct mutex {}
    internal partial struct myError {}
    internal partial struct nonSSAable {}
    internal partial struct obj {}
    internal partial struct obj12 {}
    [GoValueClone("o")] internal partial struct objWith<T> {}
    internal partial struct objtype {}
    internal partial struct panicStructKey {}
    internal partial struct point {}
    internal partial struct response {}
    [GoLocalName("ThreadEntry32")] internal partial struct resumeChildThread_ThreadEntry32 {}
    internal partial struct rwmutexReadWrite {}
    internal partial struct rwmutexWrite {}
    internal partial struct rwmutexWriteRead {}
    [GoValueClone("D")] internal partial struct smallPointerMix {}
    internal partial struct smallScalar {}
    internal partial struct smallType {}
    internal partial struct stringdataᴛ1 {}
    internal partial struct struct0 {}
    internal partial struct struct24 {}
    internal partial struct struct32 {}
    internal partial struct struct40 {}
    internal partial struct structKey {}
    internal partial struct structWithMethod {}
    internal partial struct tbFrame {}
    [GoValueClone("i")] internal partial struct testArgsType8a {}
    [GoValueClone("i")] internal partial struct testArgsType8b {}
    [GoValueClone("i")] internal partial struct testArgsType8c {}
    [GoValueClone("i")] internal partial struct testArgsType8d {}
    internal partial struct testCallers_want {}
    [GoLocalName("crashTest")] internal partial struct testCrashHandler_crashTest {}
    [GoValueClone("x")] internal partial struct testTracebackGenericTyp<P> {}
    internal partial struct testprogᴛ1 {}
    internal partial struct testsᴛ1 {}
    internal partial struct traceback {}
    internal partial struct ttiResult {}
    internal partial struct ttiWrapper {}
    internal partial struct uint8Pair {}
    internal partial struct xtreeNode {}
    public partial interface I {}
    public partial interface I1 {}
    public partial interface I2 {}
    public partial interface Iface {}
    public partial interface Key {}
    public partial interface Tinter {}
    [GoValueClone("e")] public partial struct BigStruct {}
    public partial struct BytesKey {}
    public partial struct ComplexAlgKey {}
    public partial struct DLL {}
    public partial struct EfaceKey {}
    public partial struct FloatInt {}
    public partial struct HashSet {}
    public partial struct IfaceImpl {}
    public partial struct IfaceKey {}
    public partial struct Int32Key {}
    public partial struct Int64Key {}
    [GoValueClone("x")] public partial struct LargeStruct {}
    public partial struct Matrix {}
    public partial struct MyNode {}
    public partial struct Object1 {}
    public partial struct Object2 {}
    public partial struct Ptr {}
    public partial struct PtrScalar {}
    public partial struct ScalarPtr {}
    public partial struct T16 {}
    public partial struct T32 {}
    public partial struct T64 {}
    public partial struct T8 {}
    public partial struct TL {}
    public partial struct TM {}
    public partial struct TS {}
    public partial struct Tint {}
    public partial struct TintPointer {}
    public partial struct Tintptr {}
    public partial struct Tslice {}
    public partial struct Tstr {}
    public partial struct Visitor {}
    public partial struct smallPointer {}
    [GoValueClone("y")] public partial struct stkobjT {}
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
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸmaps() => builtin.initPackage(typeof(@internal.runtime.maps_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸsys() => builtin.initPackage(typeof(@internal.runtime.sys_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸruntimeꓸsyscallꓸwindows() => builtin.initPackage(typeof(@internal.runtime.syscall.windows_package));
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
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.runtime_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(runtime_test_package.BytesKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛBytesKey;
[GoMethodHost(typeof(runtime_test_package.DLL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛDLL;
[GoMethodHost(typeof(runtime_test_package.EfaceKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛEfaceKey;
[GoMethodHost(typeof(runtime_test_package.HashSet)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛHashSet;
[GoMethodHost(typeof(runtime_test_package.IfaceImpl)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛIfaceImpl;
[GoMethodHost(typeof(runtime_test_package.IfaceKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛIfaceKey;
[GoMethodHost(typeof(runtime_test_package.Int32Key)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛInt32Key;
[GoMethodHost(typeof(runtime_test_package.Int64Key)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛInt64Key;
[GoMethodHost(typeof(runtime_test_package.T16)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛT16;
[GoMethodHost(typeof(runtime_test_package.T32)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛT32;
[GoMethodHost(typeof(runtime_test_package.T64)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛT64;
[GoMethodHost(typeof(runtime_test_package.T8)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛT8;
[GoMethodHost(typeof(runtime_test_package.TL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTL;
[GoMethodHost(typeof(runtime_test_package.TM)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTM;
[GoMethodHost(typeof(runtime_test_package.TS)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTS;
[GoMethodHost(typeof(runtime_test_package.Tint)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTint;
[GoMethodHost(typeof(runtime_test_package.TintPointer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTintPointer;
[GoMethodHost(typeof(runtime_test_package.Tslice)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTslice;
[GoMethodHost(typeof(runtime_test_package.Tstr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛTstr;
[GoMethodHost(typeof(runtime_test_package.Visitor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛVisitor;
[GoMethodHost(typeof(runtime_test_package.canString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛcanString;
[GoMethodHost(typeof(runtime_test_package.cbDLL)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛcbDLL;
[GoMethodHost(typeof(runtime_test_package.cbFunc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛcbFunc;
[GoMethodHost(typeof(runtime_test_package.contentionWorker)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛcontentionWorker;
[GoMethodHost(typeof(runtime_test_package.fInter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛfInter;
[GoMethodHost(typeof(runtime_test_package.float64Stream)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛfloat64Stream;
[GoMethodHost(typeof(runtime_test_package.foo)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛfoo;
[GoMethodHost(typeof(runtime_test_package.gcCycleResult)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛgcCycleResult;
[GoMethodHost(typeof(runtime_test_package.gcExecTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛgcExecTest;
[GoMethodHost(typeof(runtime_test_package.mutex)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛmutex;
[GoMethodHost(typeof(runtime_test_package.myError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛmyError;
[GoMethodHost(typeof(runtime_test_package.panicStructKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛpanicStructKey;
[GoMethodHost(typeof(runtime_test_package.point)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛpoint;
[GoMethodHost(typeof(runtime_test_package.rwmutexReadWrite)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛrwmutexReadWrite;
[GoMethodHost(typeof(runtime_test_package.rwmutexWrite)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛrwmutexWrite;
[GoMethodHost(typeof(runtime_test_package.rwmutexWriteRead)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛrwmutexWriteRead;
[GoMethodHost(typeof(runtime_test_package.structKey)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛstructKey;
[GoMethodHost(typeof(runtime_test_package.structWithMethod)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛstructWithMethod;
[GoMethodHost(typeof(runtime_test_package.testTracebackGenericTyp<>)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛtestTracebackGenericTyp;
[GoMethodHost(typeof(runtime_test_package.ttiWrapper)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class runtime_testᴛttiWrapper;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class runtime_testᴛBytesKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ref BytesKey k) => runtime_test_package.clear⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void random(this ref BytesKey k, ж<global::go.math.rand_package.Rand> Ꮡr) => runtime_test_package.random⁔(ref k, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint bits(this ref BytesKey k) => runtime_test_package.bits⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void flipBit(this ref BytesKey k, nint i) => runtime_test_package.flipBit⁔(ref k, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static uintptr hash(this ref BytesKey k) => runtime_test_package.hash⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string name(this ref BytesKey k) => runtime_test_package.name⁔(ref k);
}
partial class runtime_testᴛDLL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<syscall.Proc> Proc(this ж<DLL> Ꮡd, @string name) => runtime_test_package.Proc⁔(Ꮡd, name);
}
partial class runtime_testᴛEfaceKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ref EfaceKey k) => runtime_test_package.clear⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void random(this ref EfaceKey k, ж<global::go.math.rand_package.Rand> Ꮡr) => runtime_test_package.random⁔(ref k, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint bits(this ref EfaceKey k) => runtime_test_package.bits⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void flipBit(this ref EfaceKey k, nint i) => runtime_test_package.flipBit⁔(ref k, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static uintptr hash(this ref EfaceKey k) => runtime_test_package.hash⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string name(this ref EfaceKey k) => runtime_test_package.name⁔(ref k);
}
partial class runtime_testᴛHashSet {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void add(this ref HashSet s, uintptr h) => runtime_test_package.add⁔(ref s, h);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addS(this ref HashSet s, @string x) => runtime_test_package.addS⁔(ref s, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addB(this ref HashSet s, slice<byte> x) => runtime_test_package.addB⁔(ref s, x);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void addS_seed(this ref HashSet s, @string x, uintptr seed) => runtime_test_package.addS_seed⁔(ref s, x, seed);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void check(this ref HashSet s, ж<testing.T> Ꮡt) => runtime_test_package.check⁔(ref s, Ꮡt);
}
partial class runtime_testᴛIfaceImpl {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void f(this IfaceImpl _) => runtime_test_package.f⁔(_);
}
partial class runtime_testᴛIfaceKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ref IfaceKey k) => runtime_test_package.clear⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void random(this ref IfaceKey k, ж<global::go.math.rand_package.Rand> Ꮡr) => runtime_test_package.random⁔(ref k, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint bits(this ref IfaceKey k) => runtime_test_package.bits⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void flipBit(this ref IfaceKey k, nint i) => runtime_test_package.flipBit⁔(ref k, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static uintptr hash(this ref IfaceKey k) => runtime_test_package.hash⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string name(this ref IfaceKey k) => runtime_test_package.name⁔(ref k);
}
partial class runtime_testᴛInt32Key {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ref Int32Key k) => runtime_test_package.clear⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void random(this ref Int32Key k, ж<global::go.math.rand_package.Rand> Ꮡr) => runtime_test_package.random⁔(ref k, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint bits(this ref Int32Key k) => runtime_test_package.bits⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void flipBit(this ref Int32Key k, nint i) => runtime_test_package.flipBit⁔(ref k, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static uintptr hash(this ref Int32Key k) => runtime_test_package.hash⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string name(this ref Int32Key k) => runtime_test_package.name⁔(ref k);
}
partial class runtime_testᴛInt64Key {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clear(this ref Int64Key k) => runtime_test_package.clear⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void random(this ref Int64Key k, ж<global::go.math.rand_package.Rand> Ꮡr) => runtime_test_package.random⁔(ref k, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint bits(this ref Int64Key k) => runtime_test_package.bits⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void flipBit(this ref Int64Key k, nint i) => runtime_test_package.flipBit⁔(ref k, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static uintptr hash(this ref Int64Key k) => runtime_test_package.hash⁔(ref k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string name(this ref Int64Key k) => runtime_test_package.name⁔(ref k);
}
partial class runtime_testᴛT16 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this T16 _) => runtime_test_package.Method1⁔(_);
}
partial class runtime_testᴛT32 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this T32 _) => runtime_test_package.Method1⁔(_);
}
partial class runtime_testᴛT64 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this T64 _) => runtime_test_package.Method1⁔(_);
}
partial class runtime_testᴛT8 {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this T8 _) => runtime_test_package.Method1⁔(_);
}
partial class runtime_testᴛTL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this TL _) => runtime_test_package.Method1⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method2(this TL _) => runtime_test_package.Method2⁔(_);
}
partial class runtime_testᴛTM {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this TM _) => runtime_test_package.Method1⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method2(this TM _) => runtime_test_package.Method2⁔(_);
}
partial class runtime_testᴛTS {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this TS _) => runtime_test_package.Method1⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method2(this TS _) => runtime_test_package.Method2⁔(_);
}
partial class runtime_testᴛTint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void m(this ref Tint t) => runtime_test_package.m⁔(ref t);
}
partial class runtime_testᴛTintPointer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void m(this ref TintPointer _) => runtime_test_package.m⁔(ref _);
}
partial class runtime_testᴛTslice {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this Tslice _) => runtime_test_package.Method1⁔(_);
}
partial class runtime_testᴛTstr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Method1(this Tstr _) => runtime_test_package.Method1⁔(_);
}
partial class runtime_testᴛVisitor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ast.Visitor Visit(this ж<Visitor> Ꮡv, ast.Node n) => runtime_test_package.Visit⁔(Ꮡv, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void checkAddr(this ref Visitor v, ast.Node n) => runtime_test_package.checkAddr⁔(ref v, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string print(this ref Visitor v, ast.Node n) => runtime_test_package.print⁔(ref v, n);
}
partial class runtime_testᴛcanString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this canString c) => runtime_test_package.String⁔(c);
}
partial class runtime_testᴛcbDLL {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void makeSrc(this ref cbDLL d, ж<testing.T> Ꮡt, @string path) => runtime_test_package.makeSrc⁔(ref d, Ꮡt, path);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string build(this ref cbDLL d, ж<testing.T> Ꮡt, @string dir) => runtime_test_package.build⁔(ref d, Ꮡt, dir);
}
partial class runtime_testᴛcbFunc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string cName(this cbFunc f, bool cdecl) => runtime_test_package.cName⁔(f, cdecl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void cSrc(this cbFunc f, Δio.Writer w, bool cdecl) => runtime_test_package.cSrc⁔(f, w, cdecl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void testOne(this cbFunc f, ж<testing.T> Ꮡt, ж<syscall.DLL> Ꮡdll, bool cdecl, uintptr cb) => runtime_test_package.testOne⁔(f, Ꮡt, Ꮡdll, cdecl, cb);
}
partial class runtime_testᴛcontentionWorker {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void run(this ж<contentionWorker> Ꮡw) => runtime_test_package.run⁔(Ꮡw);
}
partial class runtime_testᴛfInter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void F(this fInter x) => runtime_test_package.F⁔(x);
}
partial class runtime_testᴛfloat64Stream {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream delay(this float64Stream f, nint cycles) => runtime_test_package.delay⁔(f, cycles);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream scale(this float64Stream f, float64 amt) => runtime_test_package.scale⁔(f, amt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream offset(this float64Stream f, float64 amt) => runtime_test_package.offset⁔(f, amt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream sum(this float64Stream f, params ꓸꓸꓸfloat64Stream fsʗp) => runtime_test_package.sum⁔(f, fsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream quantize(this float64Stream f, float64 mult) => runtime_test_package.quantize⁔(f, mult);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream min(this float64Stream f, float64 min) => runtime_test_package.min⁔(f, min);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream max(this float64Stream f, float64 max) => runtime_test_package.max⁔(f, max);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64Stream limit(this float64Stream f, float64 min, float64 max) => runtime_test_package.limit⁔(f, min, max);
}
partial class runtime_testᴛfoo {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void method1(this ref foo f) => runtime_test_package.method1⁔(ref f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void method2(this ref foo f) => runtime_test_package.method2⁔(ref f);
}
partial class runtime_testᴛgcCycleResult {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64 goalRatio(this ref gcCycleResult r) => runtime_test_package.goalRatio⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64 runway(this ref gcCycleResult r) => runtime_test_package.runway⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static float64 triggerRatio(this ref gcCycleResult r) => runtime_test_package.triggerRatio⁔(ref r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this ref gcCycleResult r) => runtime_test_package.String⁔(ref r);
}
partial class runtime_testᴛgcExecTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static gcCycle next(this ref gcExecTest e) => runtime_test_package.next⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void check(this ref gcExecTest e, ж<testing.T> Ꮡt, slice<gcCycleResult> results) => runtime_test_package.check⁔(ref e, Ꮡt, results);
}
partial class runtime_testᴛmutex {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock1(this ж<mutex> Ꮡm) => runtime_test_package.Lock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock1(this ж<mutex> Ꮡm) => runtime_test_package.Unlock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock2(this ж<mutex> Ꮡm) => runtime_test_package.Lock2⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock2(this ж<mutex> Ꮡm) => runtime_test_package.Unlock2⁔(Ꮡm);
}
partial class runtime_testᴛmyError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this myError _) => runtime_test_package.Error⁔(_);
}
partial class runtime_testᴛpanicStructKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this panicStructKey p) => runtime_test_package.String⁔(p);
}
partial class runtime_testᴛpoint {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void negate(this ref point p) => runtime_test_package.negate⁔(ref p);
}
partial class runtime_testᴛrwmutexReadWrite {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock1(this ж<rwmutexReadWrite> Ꮡm) => runtime_test_package.Lock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock1(this ж<rwmutexReadWrite> Ꮡm) => runtime_test_package.Unlock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock2(this ж<rwmutexReadWrite> Ꮡm) => runtime_test_package.Lock2⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock2(this ж<rwmutexReadWrite> Ꮡm) => runtime_test_package.Unlock2⁔(Ꮡm);
}
partial class runtime_testᴛrwmutexWrite {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock1(this ж<rwmutexWrite> Ꮡm) => runtime_test_package.Lock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock1(this ж<rwmutexWrite> Ꮡm) => runtime_test_package.Unlock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock2(this ж<rwmutexWrite> Ꮡm) => runtime_test_package.Lock2⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock2(this ж<rwmutexWrite> Ꮡm) => runtime_test_package.Unlock2⁔(Ꮡm);
}
partial class runtime_testᴛrwmutexWriteRead {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock1(this ж<rwmutexWriteRead> Ꮡm) => runtime_test_package.Lock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock1(this ж<rwmutexWriteRead> Ꮡm) => runtime_test_package.Unlock1⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock2(this ж<rwmutexWriteRead> Ꮡm) => runtime_test_package.Lock2⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock2(this ж<rwmutexWriteRead> Ꮡm) => runtime_test_package.Unlock2⁔(Ꮡm);
}
partial class runtime_testᴛstructKey {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this structKey _) => runtime_test_package.String⁔(_);
}
partial class runtime_testᴛstructWithMethod {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string caller(this structWithMethod s) => runtime_test_package.caller⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<uintptr> callers(this structWithMethod s) => runtime_test_package.callers⁔(s);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string stack(this structWithMethod s) => runtime_test_package.stack⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void nop(this structWithMethod s) => runtime_test_package.nop⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void inlinablePanic(this structWithMethod s) => runtime_test_package.inlinablePanic⁔(s);
}
partial class runtime_testᴛtestTracebackGenericTyp {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint M<P>(this testTracebackGenericTyp<P> t, slice<byte> buf) => runtime_test_package.M⁔<P>(t, buf);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static nint Inlined<P>(this testTracebackGenericTyp<P> t, slice<byte> buf) => runtime_test_package.Inlined⁔<P>(t, buf);
}
partial class runtime_testᴛttiWrapper {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static ж<ttiResult> m1(this ttiWrapper w) => runtime_test_package.m1⁔(w);
}
// </MethodForwarders>
