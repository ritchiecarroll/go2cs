// go2cs metadata anchor for the INTERNAL (white-box bridge) test class: GoImplement /
// GoImplicitConv attributes whose GENERATED code must merge with a bridge-declared type
// anchor here — the source generators host output in the first class of the
// attribute-bearing file, and only this file's first class is the bridge. Records for
// production and external-test types stay in package_test_info.cs.

// <ImportedTypeAliases>
using context = go.context_package;
using driver = go.database.sql.driver_package;
using reflect = go.reflect_package;
using testing = go.testing_package;
// </ImportedTypeAliases>

using go;
using static go.database.sql_package;
using static go.database.sql_internal_test_package;
using System.ComponentModel;
using System.Diagnostics;
using System.Runtime.CompilerServices;

// <ExportedTypeAliases>
[assembly: GoDynamicTypeLift("64617461626173652f73716c2e646561646c696e6572", "waitCondition_deadliner")]
[assembly: GoDynamicTypeLift("696e746572666163657b446561646c696e652829202874696d652e54696d652c20626f6f6c297d", "waitCondition_deadliner")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e4d757465783b20666e2066756e632829206572726f727d", "hookOpenErrᴛ1")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e4d757465783b20666e2066756e63282a64617461626173652f73716c2e66616b65436f6e6e2c206572726f72297d", "hookPostCloseConnᴛ1")]
// </ExportedTypeAliases>

// <InterfaceImplementations>
[assembly: GoImplement<Dummy, go.database.sql.driver_package.Driver>(Promoted = true)]
[assembly: GoImplement<Dummy, go.database.sql.driver_package.Driver>]
[assembly: GoImplement<anyTypeConverter, go.database.sql.driver_package.ValueConverter>]
[assembly: GoImplement<badConn, go.database.sql.driver_package.Conn>]
[assembly: GoImplement<badDriver, go.database.sql.driver_package.Driver>]
[assembly: GoImplement<concurrentDBExecTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentDBQueryTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentRandomTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentStmtExecTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentStmtQueryTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentTxExecTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentTxQueryTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentTxStmtExecTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<concurrentTxStmtQueryTest, concurrentTest>(Pointer = true)]
[assembly: GoImplement<ctxOnlyConn, go.database.sql.driver_package.Conn>(Pointer = true)]
[assembly: GoImplement<ctxOnlyConn, go.database.sql.driver_package.ExecerContext>(Pointer = true)]
[assembly: GoImplement<ctxOnlyConn, go.database.sql.driver_package.QueryerContext>(Pointer = true)]
[assembly: GoImplement<ctxOnlyDriver, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<dec, global::go.database.sql_package.decimalDecompose>]
[assembly: GoImplement<decFinite, global::go.database.sql_package.decimalDecompose>]
[assembly: GoImplement<fakeConn, go.database.sql.driver_package.Conn>(Pointer = true)]
[assembly: GoImplement<fakeConn, go.database.sql.driver_package.Validator>(Pointer = true)]
[assembly: GoImplement<fakeConn, memToucher>(Pointer = true)]
[assembly: GoImplement<fakeConnector, go.database.sql.driver_package.Connector>(Pointer = true)]
[assembly: GoImplement<fakeDriver, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<fakeDriverCtx, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<fakeDriverCtx, go.database.sql.driver_package.DriverContext>(Pointer = true)]
[assembly: GoImplement<fakeDriverString, go.database.sql.driver_package.ValueConverter>]
[assembly: GoImplement<fakeError, error>]
[assembly: GoImplement<fakeStmt, go.database.sql.driver_package.Stmt>(Pointer = true)]
[assembly: GoImplement<fakeStmt, memToucher>(Promoted = true)]
[assembly: GoImplement<fakeTx, go.database.sql.driver_package.Tx>(Pointer = true)]
[assembly: GoImplement<nvcConn, go.database.sql.driver_package.Conn>(Pointer = true)]
[assembly: GoImplement<nvcConn, go.database.sql.driver_package.NamedValueChecker>(Pointer = true)]
[assembly: GoImplement<nvcDriver, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<pingConn, go.database.sql.driver_package.Conn>]
[assembly: GoImplement<pingConn, go.database.sql.driver_package.Pinger>]
[assembly: GoImplement<pingDriver, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<rowsCursor, go.database.sql.driver_package.Rows>(Pointer = true)]
[assembly: GoImplement<stubDriverStmt, go.database.sql.driver_package.Stmt>]
[assembly: GoImplement<unknownInputsConn, go.database.sql.driver_package.Conn>]
[assembly: GoImplement<unknownInputsConnector, go.database.sql.driver_package.Connector>(Pointer = true)]
[assembly: GoImplement<unknownInputsStmt, go.database.sql.driver_package.Stmt>]
[assembly: GoImplement<unknownInputsValueConverter, go.database.sql.driver_package.ValueConverter>]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(TestMultiResultSetQuery_row1))]
[assembly: GoFieldAccess(typeof(TestMultiResultSetQuery_row2))]
[assembly: GoFieldAccess(typeof(TestQueryContext_row))]
[assembly: GoFieldAccess(typeof(TestQueryNamedArg_row))]
[assembly: GoFieldAccess(typeof(TestQuery_row))]
[assembly: GoFieldAccess(typeof(TestRowsCloseError_row))]
[assembly: GoFieldAccess(typeof(ctxOnlyConn))]
[assembly: GoFieldAccess(typeof(ctxOnlyDriver))]
[assembly: GoFieldAccess(typeof(fakeConn))]
[assembly: GoFieldAccess(typeof(fakeConnector))]
[assembly: GoFieldAccess(typeof(fakeDB))]
[assembly: GoFieldAccess(typeof(fakeDriver))]
[assembly: GoFieldAccess(typeof(fakeStmt))]
[assembly: GoFieldAccess(typeof(fakeTx))]
[assembly: GoFieldAccess(typeof(nvcDriver))]
[assembly: GoFieldAccess(typeof(pingDriver))]
[assembly: GoFieldAccess(typeof(row))]
[assembly: GoFieldAccess(typeof(rowsCursor))]
[assembly: GoFieldAccess(typeof(table))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("database/sql/convert_test.go", "convert_test.cs", "ABUmAEVclAChAfQBgqaCpoKmgqaCpoKmgrKCgoKUooKUgpSClIKUgpSCpIKkgqSCpIKUgqSClIKCgqLGgoKClIKCgriClILKgoKCgpSClIKClIIACRTKgoKCgoKUgqaClIIADg6SAA8ogqaCgpKClIKCgoKCuIK4soKCAAcQgqS2griSlIIACAqShJSCgtyC+qKClAALBoKCgoIALmSCgoKCgpSCAAsYooKCpoKUpIKCxoKCuIKUlAAIEqKCgqaClKTGgriClJQACQaCAAcaspKCgoKClJSClII=", "220-223:1;363-379:1;381-386:2;403-405:3;590-605:1", "", "94=Unix/1/7/19,UTC/1/6/19,Unix/2/7/20,FixedZone/1/1/20,In/1/1/20,Unix/3/7/21,UTC/2/6/21,Unix/4/7/23,UTC/3/6/23,Unix/5/7/24,UTC/4/6/24,Unix/6/7/24,UTC/5/6/24,Unix/7/7/53,UTC/6/6/53;427=Unix/1/1/18,UTC/1/1/18")]
[assembly: GoPositionMap("database/sql/fakedb_test.go", "fakedb_test.cs", "AD9+goKCpoLmgoKUgu6UggAPIoKmggAJFIIAIlSCprKCggAeSpSCAAwOgoKCgoKCAAsUgoKCggAFEAAIAoKCgoKCpoKClJSUgoKClIKUgoKCgpSmooKCgpSCgoKUpqKCgoKUooKCgpSClIKmgqiSgpSCpqKCgoKClIKUpoKCgoKCpoKUuIKClIKClIKUguaigpSClIKCAAkQgoKCgryipoKCgoKUppSCAAoGooKSgpSCgoKClIKCgqaCgpSClIKUgqaCggAKBoLIppSmyoKClKaUpsqCgpSmoqzSgoKUlIKCgpSCgoKUkoKCgpSCgqaClKiygoKUgoKCgoKUgpSowoKClIKCgoKClJKCgoKUlIKUlLS0goKClLSClIKClIKCgpS0gpSUgpKm7IKmooKCpoKmgoKygoKUgoKUgqSCtIKClIK2goKUgoKCuIKC5oK4goLYtLTYtIKUgpSClJSmgoKUgpSmgoKUgpSClIKCgpSClKbagqaUooKUgqaClIKmgoKUlIKmptaCpIKkgpSkyJSmgoKCpqzSgoKUgoKCgqaCpIKClIKCgoKUgoKCpoKmlJSCuIKU7IIACAaigpSCpoKUgqaCgqaCgoKmgoKUgoKCgoKmgoKCuIKCgpQAFDKmlIKCgoKClKaCgriCgoKClIKUlIKClIKmgqaCgpTGgoK2lIKClIKUpgAIEqaCgpTsgoKClILsgoKClIIAGj6CgqaCgoKmpoKCgoKCpoKmggAICoKCpoKUgoKClIKmggAIDpSCgpSUpoKCpoKCgoKClAALFoK0pIKUlNqCpoKUpKSkpKSktra2tqSkpJSmgpSkpKSkpKSkpKSkpKSklA==", "416-431:1", "", "", "", "451:53,452:9")]
[assembly: GoPositionMap("database/sql/sql_test.go", "sql_test.cs", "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", "33-37:1;38-42:2;43-52:3;105-113:1;106-111:1.1;115-115:2;117-117:3;119-119:4;126-126:5;127-127:6;128-134:7;153-157:1;177-180:2;204-207:1;394-397:1;403-407:1;430-433:1;471-474:1;644-656:1;667-675:2;690-693:3;972-979:1;1414-1420:1;1428-1445:2;1429-1440:2.1;1441-1443:2.2;1516-1540:1;1596-1600:1;1729-1732:1;1739-1739:1;1752-1754:1;1755-1755:2;1764-1766:3;2053-2057:1;2091-2097:2;2166-2170:1;2229-2233:1;2240-2240:2;2247-2251:3;2254-2258:4;2345-2345:1;2346-2346:2;2410-2417:3;2437-2441:1;2469-2475:2;2504-2506:3;2532-2538:1;2678-2712:1;2689-2697:1.1;2756-2761:2;2772-2777:3;2858-2861:1;2862-2864:2;2865-2869:3;2927-2931:1;2932-2932:2;2943-3003:3;2957-2966:3.1;2967-2982:3.2;3078-3106:1;3083-3090:1.1;3109-3112:2;3117-3123:3;3128-3135:4;3138-3140:5;3151-3154:6;3167-3173:7;3186-3210:1;3190-3195:1.1;3213-3225:2;3214-3224:2.1;3230-3244:3;3231-3243:3.1;3574-3583:1;3607-3609:1;3662-3692:1;3663-3666:1.1;3717-3732:1;3718-3721:1.1;3754-3761:1;3762-3762:2;3831-3833:1;3865-3873:1;3948-3950:1;3960-3962:2;4017-4019:1;4021-4023:2;4024-4078:3;4045-4047:3.1;4395-4407:1;4409-4421:2;4426-4428:1;4544-4547:1;4559-4561:2;4685-4693:1;4840-4849:1;4859-4865:1;4886-4896:1;4897-4897:2;4899-4912:3;4913-4925:4;4926-4957:5;4958-4968:6", "", "724=Named/1/2/3,Named/2/2/4;1683=Invoke/1/1/17;3156=Invoke/1/1/8", "374:17,420:17,535:17,842:17,1088:17,1156:17,1219:17,1265:17,1289:17,1296:17,1329:17,1430:17,1477:17,1538:17,1545:17,1573:17,1598:17,1605:17,1631:17,1666:17,1720:17,1730:17,1741:17,1805:25,1841:17,2258:17,2356:17,2363:17,2370:17,2675:17,3091:17,3164:29,3311:17,3324:17,3384:17,3469:29,3481:29,3535:17,3567:17,3702:17,3720:17,4159:17,4268:25,4311:17,4327:25,4352:17,4405:17,4412:17,4419:17,4426:17,4812:17,4867:17,4899:17,5000:17,5009:17,5164:17,5206:23,5244:17,5275:17,5303:17,5332:17,5454:17,5620:17", "171:57,172:13,1686:53,1687:13,2073:49,2074:9,2633:60,2634:9,2644:60,2645:9,2771:55,2772:17,3354:67,3355:9,3432:65,3433:17,4260:60,4261:17,4321:60,4322:17,4369:50,4370:9,4646:51,4647:9,5444:49,5445:9")]
// </GoSourcePositionMaps>

namespace go.database;

using static go.database.sql_package;
using static go.database.sql_internal_test_package;
using context = go.context_package;
using driver = go.database.sql.driver_package;
using reflect = go.reflect_package;
using testing = go.testing_package;

[GoPackage("sql")]
public static partial class sql_internal_test_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    [GoLocalName("deadliner")] partial interface waitCondition_deadliner {}
    [GoValueClone("@out")] partial struct TestDecimal_list {}
    [GoLocalName("execTest")] partial struct TestExec_execTest {}
    [GoLocalName("row1")] partial struct TestMultiResultSetQuery_row1 {}
    [GoLocalName("row2")] partial struct TestMultiResultSetQuery_row2 {}
    [GoLocalName("row")] partial struct TestQueryContext_row {}
    [GoLocalName("row")] partial struct TestQueryNamedArg_row {}
    [GoLocalName("row")] partial struct TestQuery_row {}
    [GoLocalName("row")] partial struct TestRowsCloseError_row {}
    [GoLocalName("Str")] partial struct TestTypedString_Str {}
    [GoLocalName("userDefinedBytes")] partial struct TestUserDefinedBytes_userDefinedBytes {}
    [GoValueClone("coefficient")] partial struct dec {}
    [GoValueClone("coefficient")] partial struct decFinite {}
    [GoLocalName("dbConn")] partial struct init_dbConn {}
    [GoValueClone("rows")] partial struct nullTestSpec {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsql() => builtin.initPackage(typeof(go.database.sql_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsqlꓸdriver() => builtin.initPackage(typeof(go.database.sql.driver_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸflag() => builtin.initPackage(typeof(flag_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸrace() => builtin.initPackage(typeof(@internal.race_package));
    [GoInit] internal static void initᴛᴛimportꓸinternalꓸtestenv() => builtin.initPackage(typeof(@internal.testenv_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸosꓸsignal() => builtin.initPackage(typeof(go.os.signal_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(global::go.database.sql_package.DB)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛDB;
[GoMethodHost(typeof(sql_internal_test_package.Valuer_P)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛValuer_P;
[GoMethodHost(typeof(sql_internal_test_package.Valuer_V)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛValuer_V;
[GoMethodHost(typeof(sql_internal_test_package.alwaysErrScanner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛalwaysErrScanner;
[GoMethodHost(typeof(sql_internal_test_package.alwaysErrValuer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛalwaysErrValuer;
[GoMethodHost(typeof(sql_internal_test_package.anyTypeConverter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛanyTypeConverter;
[GoMethodHost(typeof(sql_internal_test_package.badConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛbadConn;
[GoMethodHost(typeof(sql_internal_test_package.badDriver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛbadDriver;
[GoMethodHost(typeof(sql_internal_test_package.concurrentDBExecTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentDBExecTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentDBQueryTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentDBQueryTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentRandomTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentRandomTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentStmtExecTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentStmtExecTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentStmtQueryTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentStmtQueryTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentTxExecTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentTxExecTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentTxQueryTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentTxQueryTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentTxStmtExecTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentTxStmtExecTest;
[GoMethodHost(typeof(sql_internal_test_package.concurrentTxStmtQueryTest)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛconcurrentTxStmtQueryTest;
[GoMethodHost(typeof(sql_internal_test_package.ctxOnlyConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛctxOnlyConn;
[GoMethodHost(typeof(sql_internal_test_package.ctxOnlyDriver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛctxOnlyDriver;
[GoMethodHost(typeof(sql_internal_test_package.dec)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛdec;
[GoMethodHost(typeof(sql_internal_test_package.decFinite)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛdecFinite;
[GoMethodHost(typeof(sql_internal_test_package.fakeConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeConn;
[GoMethodHost(typeof(sql_internal_test_package.fakeConnector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeConnector;
[GoMethodHost(typeof(sql_internal_test_package.fakeDB)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeDB;
[GoMethodHost(typeof(sql_internal_test_package.fakeDriver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeDriver;
[GoMethodHost(typeof(sql_internal_test_package.fakeDriverCtx)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeDriverCtx;
[GoMethodHost(typeof(sql_internal_test_package.fakeDriverString)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeDriverString;
[GoMethodHost(typeof(sql_internal_test_package.fakeError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeError;
[GoMethodHost(typeof(sql_internal_test_package.fakeStmt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeStmt;
[GoMethodHost(typeof(sql_internal_test_package.fakeTx)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛfakeTx;
[GoMethodHost(typeof(sql_internal_test_package.issue69728Type)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛissue69728Type;
[GoMethodHost(typeof(sql_internal_test_package.nvcConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛnvcConn;
[GoMethodHost(typeof(sql_internal_test_package.nvcDriver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛnvcDriver;
[GoMethodHost(typeof(sql_internal_test_package.pingConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛpingConn;
[GoMethodHost(typeof(sql_internal_test_package.pingDriver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛpingDriver;
[GoMethodHost(typeof(sql_internal_test_package.rowsCursor)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛrowsCursor;
[GoMethodHost(typeof(sql_internal_test_package.stubDriverStmt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛstubDriverStmt;
[GoMethodHost(typeof(sql_internal_test_package.table)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛtable;
[GoMethodHost(typeof(sql_internal_test_package.testScanner)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛtestScanner;
[GoMethodHost(typeof(sql_internal_test_package.unknownInputsConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛunknownInputsConn;
[GoMethodHost(typeof(sql_internal_test_package.unknownInputsConnector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛunknownInputsConnector;
[GoMethodHost(typeof(sql_internal_test_package.unknownInputsStmt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛunknownInputsStmt;
[GoMethodHost(typeof(sql_internal_test_package.unknownInputsValueConverter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class sql_internal_testᴛunknownInputsValueConverter;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class sql_internal_testᴛDB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint numDeps(this ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.numDeps⁔(Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint numDepsPoll(this ж<global::go.database.sql_package.DB> Ꮡdb, ж<testing.T> Ꮡt, nint want) => sql_internal_test_package.numDepsPoll⁔(Ꮡdb, Ꮡt, want);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint numFreeConns(this ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.numFreeConns⁔(Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint numOpenConns(this ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.numOpenConns⁔(Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void clearAllConns(this ж<global::go.database.sql_package.DB> Ꮡdb, ж<testing.T> Ꮡt) => sql_internal_test_package.clearAllConns⁔(Ꮡdb, Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void dumpDeps(this ref global::go.database.sql_package.DB db, ж<testing.T> Ꮡt) => sql_internal_test_package.dumpDeps⁔(ref db, Ꮡt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void dumpDep(this ref global::go.database.sql_package.DB db, ж<testing.T> Ꮡt, nint depth, global::go.database.sql_package.finalCloser dep, map<global::go.database.sql_package.finalCloser, bool> seen) => sql_internal_test_package.dumpDep⁔(ref db, Ꮡt, depth, dep, seen);
}
partial class sql_internal_testᴛValuer_P {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this ж<Valuer_P> Ꮡp) => sql_internal_test_package.Value⁔(Ꮡp);
}
partial class sql_internal_testᴛValuer_V {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this Valuer_V v) => sql_internal_test_package.Value⁔(v);
}
partial class sql_internal_testᴛalwaysErrScanner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Scan(this alwaysErrScanner _Δp0, any _Δp1) => sql_internal_test_package.Scan⁔(_Δp0, _Δp1);
}
partial class sql_internal_testᴛalwaysErrValuer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driverꓸValue, error) Value(this alwaysErrValuer v) => sql_internal_test_package.Value⁔(v);
}
partial class sql_internal_testᴛanyTypeConverter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driverꓸValue, error) ConvertValue(this anyTypeConverter _, any v) => sql_internal_test_package.ConvertValue⁔(_, v);
}
partial class sql_internal_testᴛbadConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) Prepare(this badConn bc, @string query) => sql_internal_test_package.Prepare⁔(bc, query);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this badConn bc) => sql_internal_test_package.Close⁔(bc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) Begin(this badConn bc) => sql_internal_test_package.Begin⁔(bc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this badConn bc, @string query, slice<driverꓸValue> args) => sql_internal_test_package.Exec⁔(bc, query, args);
}
partial class sql_internal_testᴛbadDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Open(this badDriver bd, @string name) => sql_internal_test_package.Open⁔(bd, name);
}
partial class sql_internal_testᴛconcurrentDBExecTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentDBExecTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentDBExecTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentDBExecTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentDBQueryTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentDBQueryTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentDBQueryTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentDBQueryTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentRandomTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentRandomTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentRandomTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentRandomTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentStmtExecTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentStmtExecTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentStmtExecTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentStmtExecTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentStmtQueryTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentStmtQueryTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentStmtQueryTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentStmtQueryTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentTxExecTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentTxExecTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentTxExecTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentTxExecTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentTxQueryTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentTxQueryTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentTxQueryTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentTxQueryTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentTxStmtExecTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentTxStmtExecTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentTxStmtExecTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentTxStmtExecTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛconcurrentTxStmtQueryTest {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void init(this ref concurrentTxStmtQueryTest c, testing.TB t, ж<global::go.database.sql_package.DB> Ꮡdb) => sql_internal_test_package.init⁔(ref c, t, Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref concurrentTxStmtQueryTest c, testing.TB t) => sql_internal_test_package.finish⁔(ref c, t);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error test(this ref concurrentTxStmtQueryTest c, testing.TB t) => sql_internal_test_package.test⁔(ref c, t);
}
partial class sql_internal_testᴛctxOnlyConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) Begin(this ref ctxOnlyConn c) => sql_internal_test_package.Begin⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref ctxOnlyConn c) => sql_internal_test_package.Close⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) Prepare(this ref ctxOnlyConn c, @string q) => sql_internal_test_package.Prepare⁔(ref c, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) PrepareContext(this ref ctxOnlyConn c, context.Context ctx, @string q) => sql_internal_test_package.PrepareContext⁔(ref c, ctx, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) QueryContext(this ref ctxOnlyConn c, context.Context ctx, @string q, slice<driver.NamedValue> args) => sql_internal_test_package.QueryContext⁔(ref c, ctx, q, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ref ctxOnlyConn c, context.Context ctx, @string q, slice<driver.NamedValue> args) => sql_internal_test_package.ExecContext⁔(ref c, ctx, q, args);
}
partial class sql_internal_testᴛctxOnlyDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Open(this ж<ctxOnlyDriver> Ꮡd, @string dsn) => sql_internal_test_package.Open⁔(Ꮡd, dsn);
}
partial class sql_internal_testᴛdec {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (byte form, bool negative, slice<byte> coefficient, int32 exponent) Decompose(this dec d, slice<byte> buf) => sql_internal_test_package.Decompose⁔(d, buf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Compose(this ref dec d, byte form, bool negative, slice<byte> coefficient, int32 exponent) => sql_internal_test_package.Compose⁔(ref d, form, negative, coefficient, exponent);
}
partial class sql_internal_testᴛdecFinite {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (byte form, bool negative, slice<byte> coefficient, int32 exponent) Decompose(this decFinite d, slice<byte> buf) => sql_internal_test_package.Decompose⁔(d, buf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Compose(this ref decFinite d, byte form, bool negative, slice<byte> coefficient, int32 exponent) => sql_internal_test_package.Compose⁔(ref d, form, negative, coefficient, exponent);
}
partial class sql_internal_testᴛfakeConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void touchMem(this ref fakeConn c) => sql_internal_test_package.touchMem⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void incrStat(this ж<fakeConn> Ꮡc, ж<nint> Ꮡv) => sql_internal_test_package.incrStat⁔(Ꮡc, Ꮡv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isBad(this ref fakeConn c) => sql_internal_test_package.isBad⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isDirtyAndMark(this ref fakeConn c) => sql_internal_test_package.isDirtyAndMark⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) Begin(this ж<fakeConn> Ꮡc) => sql_internal_test_package.Begin⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error ResetSession(this ref fakeConn c, context.Context ctx) => sql_internal_test_package.ResetSession⁔(ref c, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsValid(this ref fakeConn c) => sql_internal_test_package.IsValid⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Close(this ж<fakeConn> Ꮡc) => sql_internal_test_package.Close⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ref fakeConn c, @string query, slice<driverꓸValue> args) => sql_internal_test_package.Exec⁔(ref c, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ref fakeConn c, context.Context ctx, @string query, slice<driver.NamedValue> args) => sql_internal_test_package.ExecContext⁔(ref c, ctx, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) Query(this ref fakeConn c, @string query, slice<driverꓸValue> args) => sql_internal_test_package.Query⁔(ref c, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) QueryContext(this ref fakeConn c, context.Context ctx, @string query, slice<driver.NamedValue> args) => sql_internal_test_package.QueryContext⁔(ref c, ctx, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<fakeStmt>, error) prepareSelect(this ref fakeConn c, ж<fakeStmt> Ꮡstmt, slice<@string> parts) => sql_internal_test_package.prepareSelect⁔(ref c, Ꮡstmt, parts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<fakeStmt>, error) prepareCreate(this ref fakeConn c, ж<fakeStmt> Ꮡstmt, slice<@string> parts) => sql_internal_test_package.prepareCreate⁔(ref c, Ꮡstmt, parts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<fakeStmt>, error) prepareInsert(this ж<fakeConn> Ꮡc, context.Context ctx, ж<fakeStmt> Ꮡstmt, slice<@string> parts) => sql_internal_test_package.prepareInsert⁔(Ꮡc, ctx, Ꮡstmt, parts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) Prepare(this ref fakeConn c, @string query) => sql_internal_test_package.Prepare⁔(ref c, query);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) PrepareContext(this ж<fakeConn> Ꮡc, context.Context ctx, @string query) => sql_internal_test_package.PrepareContext⁔(Ꮡc, ctx, query);
}
partial class sql_internal_testᴛfakeConnector {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Connect(this ref fakeConnector c, context.Context _) => sql_internal_test_package.Connect⁔(ref c, _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.Driver Driver(this ref fakeConnector c) => sql_internal_test_package.Driver⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref fakeConnector c) => sql_internal_test_package.Close⁔(ref c);
}
partial class sql_internal_testᴛfakeDB {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void wipe(this ж<fakeDB> Ꮡdb) => sql_internal_test_package.wipe⁔(Ꮡdb);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error createTable(this ж<fakeDB> Ꮡdb, @string name, slice<@string> columnNames, slice<@string> columnTypes) => sql_internal_test_package.createTable⁔(Ꮡdb, name, columnNames, columnTypes);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<table>, bool) table(this ref fakeDB db, @string table) => sql_internal_test_package.table⁔(ref db, table);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string typ, bool ok) columnType(this ж<fakeDB> Ꮡdb, @string table, @string column) => sql_internal_test_package.columnType⁔(Ꮡdb, table, column);
}
partial class sql_internal_testᴛfakeDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Open(this ж<fakeDriver> Ꮡd, @string dsn) => sql_internal_test_package.Open⁔(Ꮡd, dsn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<fakeDB> getDB(this ж<fakeDriver> Ꮡd, @string name) => sql_internal_test_package.getDB⁔(Ꮡd, name);
}
partial class sql_internal_testᴛfakeDriverCtx {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Connector, error) OpenConnector(this ref fakeDriverCtx cc, @string name) => sql_internal_test_package.OpenConnector⁔(ref cc, name);
}
partial class sql_internal_testᴛfakeDriverString {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driverꓸValue, error) ConvertValue(this fakeDriverString _, any v) => sql_internal_test_package.ConvertValue⁔(_, v);
}
partial class sql_internal_testᴛfakeError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Error(this fakeError err) => sql_internal_test_package.Error⁔(err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Unwrap(this fakeError err) => sql_internal_test_package.Unwrap⁔(err);
}
partial class sql_internal_testᴛfakeStmt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.ValueConverter ColumnConverter(this ref fakeStmt s, nint idx) => sql_internal_test_package.ColumnConverter⁔(ref s, idx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref fakeStmt s) => sql_internal_test_package.Close⁔(ref s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ref fakeStmt s, slice<driverꓸValue> args) => sql_internal_test_package.Exec⁔(ref s, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ж<fakeStmt> Ꮡs, context.Context ctx, slice<driver.NamedValue> args) => sql_internal_test_package.ExecContext⁔(Ꮡs, ctx, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) execInsert(this ж<fakeStmt> Ꮡs, slice<driver.NamedValue> args, bool doInsert) => sql_internal_test_package.execInsert⁔(Ꮡs, args, doInsert);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) Query(this ref fakeStmt s, slice<driverꓸValue> args) => sql_internal_test_package.Query⁔(ref s, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) QueryContext(this ж<fakeStmt> Ꮡs, context.Context ctx, slice<driver.NamedValue> args) => sql_internal_test_package.QueryContext⁔(Ꮡs, ctx, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumInput(this ref fakeStmt s) => sql_internal_test_package.NumInput⁔(ref s);
}
partial class sql_internal_testᴛfakeTx {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Commit(this ref fakeTx tx) => sql_internal_test_package.Commit⁔(ref tx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Rollback(this ref fakeTx tx) => sql_internal_test_package.Rollback⁔(ref tx);
}
partial class sql_internal_testᴛissue69728Type {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driverꓸValue, error) Value(this issue69728Type t) => sql_internal_test_package.Value⁔(t);
}
partial class sql_internal_testᴛnvcConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error CheckNamedValue(this ref nvcConn c, ж<driver.NamedValue> Ꮡnv) => sql_internal_test_package.CheckNamedValue⁔(ref c, Ꮡnv);
}
partial class sql_internal_testᴛnvcDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Open(this ж<nvcDriver> Ꮡd, @string dsn) => sql_internal_test_package.Open⁔(Ꮡd, dsn);
}
partial class sql_internal_testᴛpingConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Ping(this pingConn pc, context.Context ctx) => sql_internal_test_package.Ping⁔(pc, ctx);
}
partial class sql_internal_testᴛpingDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Open(this ж<pingDriver> Ꮡpd, @string name) => sql_internal_test_package.Open⁔(Ꮡpd, name);
}
partial class sql_internal_testᴛrowsCursor {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void touchMem(this ref rowsCursor rc) => sql_internal_test_package.touchMem⁔(ref rc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void invalidateDriverOwnedMemory(this ref rowsCursor rc) => sql_internal_test_package.invalidateDriverOwnedMemory⁔(ref rc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref rowsCursor rc) => sql_internal_test_package.Close⁔(ref rc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> Columns(this ref rowsCursor rc) => sql_internal_test_package.Columns⁔(ref rc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Type ColumnTypeScanType(this ref rowsCursor rc, nint index) => sql_internal_test_package.ColumnTypeScanType⁔(ref rc, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Next(this ref rowsCursor rc, slice<driverꓸValue> dest) => sql_internal_test_package.Next⁔(ref rc, dest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool HasNextResultSet(this ref rowsCursor rc) => sql_internal_test_package.HasNextResultSet⁔(ref rc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error NextResultSet(this ref rowsCursor rc) => sql_internal_test_package.NextResultSet⁔(ref rc);
}
partial class sql_internal_testᴛstubDriverStmt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this stubDriverStmt s) => sql_internal_test_package.Close⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumInput(this stubDriverStmt s) => sql_internal_test_package.NumInput⁔(s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this stubDriverStmt s, slice<driverꓸValue> args) => sql_internal_test_package.Exec⁔(s, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) Query(this stubDriverStmt s, slice<driverꓸValue> args) => sql_internal_test_package.Query⁔(s, args);
}
partial class sql_internal_testᴛtable {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint columnIndex(this ref table t, @string name) => sql_internal_test_package.columnIndex⁔(ref t, name);
}
partial class sql_internal_testᴛtestScanner {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Scan(this testScanner ts, any src) => sql_internal_test_package.Scan⁔(ts, src);
}
partial class sql_internal_testᴛunknownInputsConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) Prepare(this unknownInputsConn _Δp0, @string _Δp1) => sql_internal_test_package.Prepare⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this unknownInputsConn _) => sql_internal_test_package.Close⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) Begin(this unknownInputsConn _) => sql_internal_test_package.Begin⁔(_);
}
partial class sql_internal_testᴛunknownInputsConnector {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Connect(this unknownInputsConnector _Δp0, context.Context _Δp1) => sql_internal_test_package.Connect⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.Driver Driver(this unknownInputsConnector _) => sql_internal_test_package.Driver⁔(_);
}
partial class sql_internal_testᴛunknownInputsStmt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this unknownInputsStmt _) => sql_internal_test_package.Close⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumInput(this unknownInputsStmt _) => sql_internal_test_package.NumInput⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this unknownInputsStmt _Δp0, slice<driverꓸValue> args) => sql_internal_test_package.Exec⁔(_Δp0, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) Query(this unknownInputsStmt _Δp0, slice<driverꓸValue> _Δp1) => sql_internal_test_package.Query⁔(_Δp0, _Δp1);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.ValueConverter ColumnConverter(this unknownInputsStmt _, nint idx) => sql_internal_test_package.ColumnConverter⁔(_, idx);
}
partial class sql_internal_testᴛunknownInputsValueConverter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driverꓸValue, error) ConvertValue(this unknownInputsValueConverter _, any v) => sql_internal_test_package.ConvertValue⁔(_, v);
}
// </MethodForwarders>
