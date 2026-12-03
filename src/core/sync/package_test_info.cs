// go2cs metadata anchor for a production-reference test project: the test assembly
// REFERENCES the colocated production project instead of
// recompiling its sources, so the production assembly is the single identity for the
// production types and no production class partial may be declared here. The first —
// and only — class is the test metadata class the go2cs-gen generators anchor
// generated adapters and partials to.
global using static global::go.sync_package;
global using static global::go.sync_internal_test_package;

// <ImportedTypeAliases>
using rand = go.math.rand_package;
using reflect = go.reflect_package;
// </ImportedTypeAliases>

using go;
using static global::go.sync_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("7374727563747b6e616d6520737472696e673b20662066756e6328297d", "misuseTestsᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<DeepCopyMap, mapInterface>(Pointer = true)]
[assembly: GoImplement<RWMutexMap, mapInterface>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<go.@internal.sync_package.HashTrieMap<any, any>, mapInterface>(Pointer = true)]
[assembly: GoImplement<sync_package.Map, mapInterface>(Pointer = true)]
[assembly: GoImplement<testing_package.T, testing_package.TB>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(BenchmarkSemaUncontended_PaddedSem))]
[assembly: GoFieldAccess(typeof(DeepCopyMap))]
[assembly: GoFieldAccess(typeof(RWMutexMap))]
[assembly: GoFieldAccess(typeof(TestWaitGroupAlign_X))]
[assembly: GoFieldAccess(typeof(go.os.exec_package.Cmd))]
[assembly: GoFieldAccess(typeof(sync_package.Cond))]

// The go statements whose goroutine the converter proved cannot recurse, by the file, line and column of
// their goǃ call: go2cs-gen starts each on golib's bounded stack reservation rather than the Go-scale default.
[assembly: GoBoundedGoroutine("cond_test.cs", 264, 9, 7)]
[assembly: GoBoundedGoroutine("example_test.cs", 53, 9, 0)]
[assembly: GoBoundedGoroutine("map_test.cs", 397, 9, 3)]
[assembly: GoBoundedGoroutine("mutex_test.cs", 103, 9, 3)]
[assembly: GoBoundedGoroutine("mutex_test.cs", 224, 5, 4)]
[assembly: GoBoundedGoroutine("mutex_test.cs", 241, 5, 5)]
[assembly: GoBoundedGoroutine("mutex_test.cs", 343, 17, 6)]
[assembly: GoBoundedGoroutine("rwmutex_test.cs", 35, 9, 0)]
[assembly: GoBoundedGoroutine("waitgroup_test.cs", 34, 9, 0)]
[assembly: GoBoundedGoroutine("waitgroup_test.cs", 97, 9, 1)]
[assembly: GoBoundedGoroutine("waitgroup_test.cs", 105, 9, 2)]
[assembly: GoBoundedGoroutine("waitgroup_test.cs", 125, 5, 3)]
[assembly: GoBoundedGoroutine("waitgroup_test.cs", 248, 13, 4)]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("sync/cond_test.go", "cond_test.cs", "ABIcgoKCgoKCgrKCgoKCpoKUgqTWgoKCgqTWlKaCgoKCgoKCsoKCgoKUgoKCpoKCgviCgoKCgoKCgrKCgoKClKaCgpSCgoKUpNaCgoKCgoKClKak1uaCgoKCooKCgoKUgoKClKKCgoKCgpSCgpSClKKCgoKCgpSUgpSCgpSClIKCpoKCgqaCooKCgpSmgoIAChaCkqaSgoKUuLiCgoK4goKCgqaCgoKCgpSCpoKmgqaCpoKmgqaCgoKUgqKCgoKClIKCgpSUlIKCgoKmgg==", "21-27:1;59-65:1;87-95:1;135-146:1;147-161:2;162-181:3;194-201:1;217-219:2;221-227:3;242-247:1;285-306:1", "", "", "", "290:48,291:9")]
[assembly: GoPositionMap("sync/example_pool_test.go", "example_pool_test.cs", "AA4eysqSpoKClIKCgoKCggAIBoI=")]
[assembly: GoPositionMap("sync/example_test.go", "example_test.cs", "AA8evKKCypSUuKqigsqUlJSUgqbWgoKClIKCooKmggAKEKKCgoKUgpSCgqKCgoKUpoIACw6SgoKUgoKigoKUgqaC", "30-33:1;52-57:1;65-67:1;70-73:2;85-92:1;95-102:2;113-116:1;119-126:2")]
[assembly: GoPositionMap("sync/map_bench_test.go", "map_bench_test.cs", "ABUqgrKSgoKmgpSCkoLcgqSUgqaCyoLcgqSUgqaCyoIACAyCpJSClIKmgsqCgoKCpoIABxCClILKgtyClLiC3IKklIKUgqaCyoKCgpTugpSCyoLcgpS4goLugpSUgsqCAAUW0pSCgoKCgoIABhjSlJSCyoKUgoKClO6ClLiC3IKUuILcgqSUgqaCyoKCgpSC7oKklIKmgsqCgoKUgu6ClLiCgu6ClIKC7oKUuILcgqSUgqaCpoLKgoKClNyCpJSCpoLKgoKClNyClLiCgu6CpJSCpoKmgsqCgoKUgu6CpJSCpoLKgoKClILugpSCkoI=", "23-37:1;33-36:1.1;45-53:1;55-59:2;67-75:1;77-81:2;89-100:1;102-115:2;121-125:1;127-131:2;137-139:1;141-145:2;153-164:1;166-175:2;181-185:1;187-191:2;197-199:1;201-207:2;215-219:1;221-225:2;223-223:2.1;236-246:1;259-263:1;265-277:2;270-273:2.1;283-285:1;287-291:2;297-299:1;301-305:2;313-321:1;323-333:2;341-349:1;351-361:2;367-369:1;371-377:2;383-389:1;395-397:1;399-403:2;411-423:1;425-433:2;441-449:1;451-459:2;465-467:1;469-475:2;483-495:1;497-507:2;515-523:1;525-535:2;541-547:1")]
[assembly: GoPositionMap("sync/map_reference_test.go", "map_reference_test.cs", "AB08goIABxLCgoKCpqKCgpSCpsKCgoKCgpSUgqbCgoKmgoKCpsKCgoKClIKCpqKCgqaigoKCpoKCgpSmooKCgqaCgoKUprKCgoKUlIKCgpSCyqKClIIACRSygoKmooKCgoKmwoKCgqaUgoKCgoKClIKmwoKCgoKCgqbCgoKCgoKCpqKCgoKCpqKCgqaCgoKCgoKClKaigoKmgpSCgoKCgpSmgoKCgsqCgoKClKaigpSC")]
[assembly: GoPositionMap("sync/map_test.go", "map_test.cs", "ACtCABEkgqSkgqSkpIKkpIKClKSCgqakgqQACRKigoKUpoKipKSmwoKCpoKSgqa2gqaCpoKmgqaCgriCgriCgriClIKCpoKCkoKUgoKCsoKCpMaCgpTugoKUgpSSgoKUgpSCpoKmlILKlLiCgoCSgoIACAiSgoKUgqaAguyAgv6CgoCCpLiCyoKCgqaCuIKClLiSgoKCmIK8opSCpoKCgoK4goKCgpSUuIKCgoKmlJSClLiCgoKClII=", "117-120:1;169-172:1;176-192:2;202-212:3;234-234:1;246-276:1;247-271:1.1;281-284:2;302-306:1;303-305:1.1;322-325:1;330-337:2;342-345:3;352-356:4;362-364:1", "", "", "", "204:55,205:9")]
[assembly: GoPositionMap("sync/mutex_test.go", "mutex_test.cs", "ABgqgoKClKaCgoKCgpSCuKKCgqaigoKCgoKUgoKCgpSCgoKClJSClKaCgpSUlIKClIKClJSCgpSClNS+gtyCgoLcgtyCgtyCgoLcgtyCgtyCgoLKgoKygpKAkoKCgqaCAAkIgoKCgsqCgoKCkoKCgoKk6oKSgoKClJTmpOSCioKCgsqigoKUgoKCgoKCgoK4uIKmgqaCpoKmruKCgoKCgoKCgoKClIK4kpTcisKCgoKCgoKCgoI=", "176-179:1;177-177:1.1;202-213:1;215-222:2;235-241:1;249-262:1;291-312:1;306-308:1.1;322-333:1", "", "188=Invoke/1/1/3", "222:17", "190:60,191:25")]
[assembly: GoPositionMap("sync/once_test.go", "once_test.cs", "AA4cgqaigJKClKaCgoKCgoKUgpSCuIKCgoKCpoKUlIK4goKSkoI=", "19-19:1;44-53:1;45-49:1.1;50-52:1.2;55-57:2;62-62:1;63-67:2", "", "49=Invoke/1/1/9", "", "50:55,51:13")]
[assembly: GoPositionMap("sync/oncefunc_test.go", "oncefunc_test.cs", "ABUokoKAkoKCgpSClJKUgriCgoKClIKAkoKClIKUgpSSlIK4goKCgpSCgJKCgpSClIKUkpSCuIKCgsrGgoKCgoKUgoKCgpSUgriCgoKClKaCgoKClJC2goKCgpSQtoKCgoKUgqSUuKaCgoKUgoKCkoKAkoKClIL4ppSCgpSCgoKmgpSC5oLUkLaQgJKQtpCAkpC2kIC2kICSkLaQgJKQtoKSgoKAkoKCgpSSgJKCgoKmlJKAkoLMkoKoxv6CAA0GgoKClKaCgrimgriSgqaCgoLcAAcQgoKUppSCgoKSuIKCgpK4goKCgpK4goKCAAcWAAgWgoKClKaUgoKCgoKCuIKCgoKCgriCgoaCgoKCuIKCgg==", "22-22:1;31-33:2;41-44:1;46-46:2;57-59:3;67-70:1;72-72:2;83-85:3;92-96:1;105-111:1;106-108:1.1;124-127:1;133-136:1;137-137:2;142-145:1;146-146:2;151-154:1;155-161:2;168-171:1;175-179:2;177-177:2.1;192-201:1;211-213:1;212-212:1.1;214-217:2;215-215:2.1;216-216:2.2;218-221:3;219-219:3.1;220-220:3.2;222-224:4;223-223:4.1;225-228:5;226-226:5.1;227-227:5.2;229-232:6;230-230:6.1;231-231:6.2;235-258:7;238-238:7.1;244-247:7.2;245-245:7.2.1;254-257:7.3;255-255:7.3.1;280-280:1;284-290:1;291-299:2;300-309:3;305-305:3.1;310-315:4;313-313:4.1;328-330:1;336-343:1;344-351:2;352-360:3;354-354:3.1;361-366:4;364-364:4.1;387-390:1;396-405:1;406-415:2;416-428:3;418-420:3.1;429-436:4;432-434:4.1", "", "119=Invoke/1/1/6;318=Invoke/1/1/3;331=Invoke/1/1/3", "", "120:63,121:17,199:64,200:17,220:104,221:9,320:63,321:21,333:63,334:21")]
[assembly: GoPositionMap("sync/pool_test.go", "pool_test.cs", "ABkqlIKCgsqCgoKAgqSAgqSAgqS4gqaCgIK2goCCpJSUlIKUgqaAgqSAgtqCgoCCpJSAgqSWkqiSpoIACBKmgoKCgpSSgoKAkpSCgri4gqaCppSCgoKClIKCgpKCgoKUgoKCgqamgriCpoKmgoKCgpSCgoKSgoLKgoKSgoKCgoK4grjKgoKSgpSUgoKCgriUpoKCAAcQggALCIKCgpSUgqKSgpSCgqKSgoKmgoKCgoLKgoKCgoKUggAFEKKCpoKCgoKUggAPEMSUgpSChJKCgqaUgriCgoKmgoKC9PyCgKaSgoKCgpSSgqaCgpSCppSCgqaUlIKC", "68-71:1;126-126:1;158-172:1;196-201:1;206-222:2;228-243:3;263-267:1;270-276:2;277-281:3;286-291:1;296-305:1;316-325:1;371-371:1;376-380:2;383-402:3", "", "", "", "434:61,435:9")]
[assembly: GoPositionMap("sync/runtime_sema_test.go", "runtime_sema_test.cs", "ABEagoqCgoLKooKUgoKCkoKUlJKmgoKCgoKCgqaUgpSUgqaCpoKmgg==", "18-24:1;34-39:1;40-42:2;44-58:3", "", "", "", "45:53,46:13")]
[assembly: GoPositionMap("sync/rwmutex_test.go", "rwmutex_test.cs", "ABEoooKCgoKmgoKCgoKCgqaClIKmgriCgoKCgpSCgoKCgoKUlIKUpoKCgoKCgpSUgpSmgoSSgoKCgoKUgoKmgriClIKClIKUlIKUlIKUgpSClIKUgoKClIKCgoKCgoKCgoLUgoKCgoKCgrKCgoKCgqaCgoKk1oKCpNYACAiCioKCgoKCgoLKgoKCgoKCgoKUgoKClKa4gqaCpoKmgg==", "163-171:1;196-206:1;211-228:1")]
[assembly: GoPositionMap("sync/waitgroup_test.go", "waitgroup_test.cs", "ABokgoKCgoKCkoKCpoKCpNaUgriCgqaC6IKCgoKmgoKCgoLElIKClIKigqaCooKmgoIACQqCioKClKaCgoKClIKCAAsMooKmgoKCgoKCgpSUgoKUgvaCioKCgoLKgoKCgoKCgoKUlLiCpoKmgoKCgoKCgoKmuIKmgqaigoKCgoKClA==", "24-28:1;55-60:1;75-78:1;81-84:2;100-102:1;109-111:1;137-139:1;149-156:1;161-172:1;185-195:1;208-217:1;212-214:1.1", "", "", "", "72:55,73:9")]
// </GoSourcePositionMaps>

namespace go;

using static global::go.sync_test_package;
using rand = go.math.rand_package;
using reflect = go.reflect_package;

[GoPackage("sync_test")]
public static partial class sync_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface mapInterface {}
    [GoLocalName("PaddedMutex")] [GoValueClone("pad")] internal partial struct BenchmarkMutexUncontended_PaddedMutex {}
    [GoLocalName("PaddedRWMutex")] [GoValueClone("pad")] internal partial struct BenchmarkRWMutexUncontended_PaddedRWMutex {}
    [GoLocalName("PaddedSem")] [GoValueClone("pad")] internal partial struct BenchmarkSemaUncontended_PaddedSem {}
    [GoLocalName("PaddedWaitGroup")] [GoValueClone("pad")] internal partial struct BenchmarkWaitGroupUncontended_PaddedWaitGroup {}
    [GoLocalName("X")] internal partial struct TestWaitGroupAlign_X {}
    internal partial struct bench {}
    internal partial struct httpPkg {}
    internal partial struct mapCall {}
    internal partial struct mapOp {}
    internal partial struct mapResult {}
    internal partial struct misuseTestsᴛ1 {}
    internal partial struct one {}
    public partial struct DeepCopyMap {}
    public partial struct RWMutexMap {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸsync() => builtin.initPackage(typeof(@internal.sync_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸexec() => builtin.initPackage(typeof(go.os.exec_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸruntimeꓸdebug() => builtin.initPackage(typeof(go.runtime.debug_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtestingꓸquick() => builtin.initPackage(typeof(go.testing.quick_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
    // Go runs every `init` in the package under test - the production files' included -
    // before the first test. The production package is a REFERENCED assembly here, whose
    // module constructor .NET would not run until something in it is touched, so that
    // initialization is forced before anything else in this test module runs.
    [GoInit] internal static void initᴛᴛproduction() {
        builtin.initPackage(typeof(global::go.sync_package));
    }
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(sync_test_package.DeepCopyMap)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sync_testᴛDeepCopyMap;
[GoMethodHost(typeof(sync_test_package.RWMutexMap)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sync_testᴛRWMutexMap;
[GoMethodHost(typeof(sync_test_package.httpPkg)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sync_testᴛhttpPkg;
[GoMethodHost(typeof(sync_test_package.mapCall)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sync_testᴛmapCall;
[GoMethodHost(typeof(sync_test_package.one)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sync_testᴛone;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class sync_testᴛDeepCopyMap {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any value, bool ok) Load(this ж<DeepCopyMap> Ꮡm, any key) => sync_test_package.Load⁔(Ꮡm, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Store(this ж<DeepCopyMap> Ꮡm, any key, any value) => sync_test_package.Store⁔(Ꮡm, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any actual, bool loaded) LoadOrStore(this ж<DeepCopyMap> Ꮡm, any key, any value) => sync_test_package.LoadOrStore⁔(Ꮡm, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any previous, bool loaded) Swap(this ж<DeepCopyMap> Ꮡm, any key, any value) => sync_test_package.Swap⁔(Ꮡm, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any value, bool loaded) LoadAndDelete(this ж<DeepCopyMap> Ꮡm, any key) => sync_test_package.LoadAndDelete⁔(Ꮡm, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Delete(this ж<DeepCopyMap> Ꮡm, any key) => sync_test_package.Delete⁔(Ꮡm, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool /*swapped*/ CompareAndSwap(this ж<DeepCopyMap> Ꮡm, any key, any old, any @new) => sync_test_package.CompareAndSwap⁔(Ꮡm, key, old, @new);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool /*deleted*/ CompareAndDelete(this ж<DeepCopyMap> Ꮡm, any key, any old) => sync_test_package.CompareAndDelete⁔(Ꮡm, key, old);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Range(this ж<DeepCopyMap> Ꮡm, Func<any, any, bool> f) => sync_test_package.Range⁔(Ꮡm, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static map<any, any> dirty(this ж<DeepCopyMap> Ꮡm) => sync_test_package.dirty⁔(Ꮡm);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear(this ж<DeepCopyMap> Ꮡm) => sync_test_package.Clear⁔(Ꮡm);
}
partial class sync_testᴛRWMutexMap {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any value, bool ok) Load(this ж<RWMutexMap> Ꮡm, any key) => sync_test_package.Load⁔(Ꮡm, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Store(this ж<RWMutexMap> Ꮡm, any key, any value) => sync_test_package.Store⁔(Ꮡm, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any actual, bool loaded) LoadOrStore(this ж<RWMutexMap> Ꮡm, any key, any value) => sync_test_package.LoadOrStore⁔(Ꮡm, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any previous, bool loaded) Swap(this ж<RWMutexMap> Ꮡm, any key, any value) => sync_test_package.Swap⁔(Ꮡm, key, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (any value, bool loaded) LoadAndDelete(this ж<RWMutexMap> Ꮡm, any key) => sync_test_package.LoadAndDelete⁔(Ꮡm, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Delete(this ж<RWMutexMap> Ꮡm, any key) => sync_test_package.Delete⁔(Ꮡm, key);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool /*swapped*/ CompareAndSwap(this ж<RWMutexMap> Ꮡm, any key, any old, any @new) => sync_test_package.CompareAndSwap⁔(Ꮡm, key, old, @new);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool /*deleted*/ CompareAndDelete(this ж<RWMutexMap> Ꮡm, any key, any old) => sync_test_package.CompareAndDelete⁔(Ꮡm, key, old);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Range(this ж<RWMutexMap> Ꮡm, Func<any, any, bool> f) => sync_test_package.Range⁔(Ꮡm, f);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Clear(this ж<RWMutexMap> Ꮡm) => sync_test_package.Clear⁔(Ꮡm);
}
partial class sync_testᴛhttpPkg {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Get(this httpPkg _, @string url) => sync_test_package.Get⁔(_, url);
}
partial class sync_testᴛmapCall {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (any, bool) apply(this mapCall c, mapInterface m) => sync_test_package.apply⁔(c, m);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Value Generate(this mapCall _, ж<rand.Rand> Ꮡr, nint size) => sync_test_package.Generate⁔(_, Ꮡr, size);
}
partial class sync_testᴛone {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Increment(this ref one o) => sync_test_package.Increment⁔(ref o);
}
// </MethodForwarders>
