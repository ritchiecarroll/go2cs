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
global using driverꓸValue = object;
using context = go.context_package;
using driver = go.database.sql.driver_package;
using net = go.net_package;
using oid = go.github.com.lib.pq.oid_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using reflect = go.reflect_package;
using time = go.time_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.lib.pq_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b42696e61727956616c7565282920285b5d627974652c206572726f72297d", "CheckNamedValue_type")]
[assembly: GoDynamicTypeLift("696e746572666163657b64617461626173652f73716c2f6472697665722e56616c7565723b2064617461626173652f73716c2e5363616e6e65727d", "Array_R0")]
[assembly: GoDynamicTypeLift("7374727563747b73796e632e4d757465783b20657272206572726f723b2064617461626173652f73716c2f6472697665722e526573756c747d", "copyin_mu")]
[assembly: GoTypeAlias("ErrorClass", "go.github.com.lib.pq.pqerror_package.Class")]
[assembly: GoTypeAlias("ErrorCode", "go.github.com.lib.pq.pqerror_package.Code")]
[assembly: GoTypeAlias("NullTime", "go.database.sql_package.NullTime")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<BoolArray, Array_R0>(Pointer = true)]
[assembly: GoImplement<ByteaArray, Array_R0>(Pointer = true)]
[assembly: GoImplement<Driver, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<Driver, go.database.sql.driver_package.Driver>]
[assembly: GoImplement<Error, PGError>(Pointer = true)]
[assembly: GoImplement<Error, error>(Pointer = true)]
[assembly: GoImplement<Float32Array, Array_R0>(Pointer = true)]
[assembly: GoImplement<Float64Array, Array_R0>(Pointer = true)]
[assembly: GoImplement<GenericArray, Array_R0>]
[assembly: GoImplement<Int32Array, Array_R0>(Pointer = true)]
[assembly: GoImplement<Int64Array, Array_R0>(Pointer = true)]
[assembly: GoImplement<NoticeHandlerConnector, go.database.sql.driver_package.Connector>(Pointer = true)]
[assembly: GoImplement<NotificationHandlerConnector, go.database.sql.driver_package.Connector>(Pointer = true)]
[assembly: GoImplement<StringArray, Array_R0>(Pointer = true)]
[assembly: GoImplement<bufio_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.Conn>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.ConnBeginTx>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.ConnPrepareContext>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.Execer>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.ExecerContext>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.NamedValueChecker>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.Pinger>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.Queryer>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.QueryerContext>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.SessionResetter>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.Tx>(Pointer = true)]
[assembly: GoImplement<conn, go.database.sql.driver_package.Validator>(Pointer = true)]
[assembly: GoImplement<copyin, go.database.sql.driver_package.Stmt>(Pointer = true)]
[assembly: GoImplement<copyin_mu, go.database.sql.driver_package.Result>(Promoted = true)]
[assembly: GoImplement<defaultDialer, Dialer>]
[assembly: GoImplement<defaultDialer, DialerContext>]
[assembly: GoImplement<net_package.Conn, io_package.Reader>]
[assembly: GoImplement<noRows, go.database.sql.driver_package.Result>]
[assembly: GoImplement<rows, go.database.sql.driver_package.Rows>(Pointer = true)]
[assembly: GoImplement<safeRetryError, error>(Pointer = true)]
[assembly: GoImplement<stmt, go.database.sql.driver_package.Stmt>(Pointer = true)]
[assembly: GoImplement<stmt, go.database.sql.driver_package.StmtExecContext>(Pointer = true)]
[assembly: GoImplement<stmt, go.database.sql.driver_package.StmtQueryContext>(Pointer = true)]
[assembly: GoImplement<strings_package.Builder, io_package.Writer>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Error))]
[assembly: GoFieldAccess(typeof(Listener))]
[assembly: GoFieldAccess(typeof(ListenerConn))]
[assembly: GoFieldAccess(typeof(NoticeHandlerConnector))]
[assembly: GoFieldAccess(typeof(NotificationHandlerConnector))]
[assembly: GoFieldAccess(typeof(conn))]
[assembly: GoFieldAccess(typeof(copyin))]
[assembly: GoFieldAccess(typeof(defaultDialer))]
[assembly: GoFieldAccess(typeof(go.crypto.tls_package.Certificate))]
[assembly: GoFieldAccess(typeof(go.crypto.tls_package.Config))]
[assembly: GoFieldAccess(typeof(go.crypto.x509_package.Certificate))]
[assembly: GoFieldAccess(typeof(go.encoding.pem_package.Block))]
[assembly: GoFieldAccess(typeof(go.net.url_package.URL))]
[assembly: GoFieldAccess(typeof(rows))]
[assembly: GoFieldAccess(typeof(stmt))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/array.go", "array.cs", "ABEcgoIABxyIpLS0tLS0tKakpKSkpKSmAAgcgpSkpIKmpoKCgpSClIKCgpSUtLS2lKiCgqaGlIKCgpS4gpSmzoKUpKSCpqaCgoKUgpSCgoKCppSqgoKmhoKCppSCgoKCpoKUpgAEEIKUpKSCpqaCgoKUgpSCgoKCppSoooKmhoKUgoKCpqYABBCClKSkgqamgoKClIKUgoKCgpSUlKiigqaGgpSCgoKmpu6CgpiChJKCgpSUlKaqhIKmqIKClKSmgvimlKSkgoLIpoKCgoKqgrqCpoLGggAKEIKCgoK8lLSCyKiCgqaUlIL4poaUgqbOgpSkpIKmpoKCgpSClIKCgoKmlKiigqaGgpSCgoKmps6ClKSkgqamgoKClIKUgoKCgpSUlKiigqaGgpSCgoKmps6ClKSkgqamgoKClIKUgoKCppSoooKmhoKUgoKCpqaugoKUlIKmgoKCuAACFoKCgoKmuIKClIKmgqaUpKSmgqaCgoKCgoKUgpSClKaCgoKUAAISwpSCpoKClIK0grTmlIKClIKUgoK0goKCgoKUlLS0goIACAqCgoKClIKUggAJDIKCgoKCgoKClLiCgoKClMaClIKCgrimsoKClIKU", "361-369:1;373-375:2", "", "435=Sprint/1/1/1,Replace/1/1/1;450=Sprint/1/1/1,Replace/1/1/1,Type/1/1/1")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/as_go126.go", "as_go126.cs", "AAokooKU")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/buf.go", "buf.cs", "ABAeooKCpqKCgqiigoKmgoKClIKCpqKCgqaCAAcQgoKCpoKCgqaCpoKmgqaCgoKUgqaCgoKUgoI=")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/conn.go", "conn.cs", "ACZEgoKCkpKEgoKCmoKCgoKCgoKCgoKCgpaCtogABRKCAA0mhgAHFoKUpKSkABIooqaCgoKmogAcTKKCgoKUqKKCgqiigpSCgoKUlIKCAAUSgqiigoKUgraCgpKWgoKUpJbCgoKCtoKCtoKCgqaCgoKUgoKUpoKCgoKUgoKogoKCgriCgoKmuoKCpoaUtoKCgpSkgoKCpqSkpIKClLiipIKClMaCgpSolLSkgoKUgoKCgqaUpIKUgoKUgpSk1oKClJSkpPqCloqqgIKCgpSkgpSClICCpKaCqKKCgpSmgqaygpSCpoKClIKClIKClKaCgriigoKUggACEoKClKaCgoKUlIKClKaCgoKmgoKUprKCpoKCgpSUgpSmgoKmooKCpoKCgoKmgoKClJSCgsaCgpSktOiC2qKCgqaCgoKCppiCgoKUnIKClIKagoKClIKmtIKClKSCtIKClKi6gt6ygqaCgqaCgoKqpKSkpIKkyIKCgpSCgpSCgpS4ooKCppSCgoKUgoKUgoKCpoKClIKClIKCpoKClKaigqaCgoKUlIKClKamgoKClKaCgoKU6KKCgoKCuoKmgoKUgoKogqaUpIKCpIKClJTKgraigoKUgpSCqoKmgoKClIKClIKCpoKCgpSCgpSmgoKUgoKU3qKClIKqhIKmgoKClIKClIKCpoKClIKClIKqgoKUgoKU6pSigoKCgoKCuJKClKaigoK0kqqCgpSCAAIQsoKClIKCqrSCgoKCgqaCgoKogpSCAAISgoLGgoKUlIKClIKClK6igoKCgpSUpICC1oCC1t6igoKCppSAgtaAgta0AAUQgoKCgpSqgoKClIKqgoKCgqaCgoKmgriCpqKIlIKClIKCloKClIKClIKClIKClIKCpoKAgraCgoKUlIKClIK0tIKCxoKCgsaCpNqypKSkpoKGpoKChKaClIKCpoKEloKClJSCpoKCgoKogqaCpoKCgoKCgrymgoKClJSCgoKCgoKmgoKUgqaCpoKCgqaCgoKCgqaCgpSCpoKmgoKCpgAEEIIACBSCgoKCgoKugoKCgpSCloKUgoKClKaCgoKmpoKCgoKClKaClIKCuIKCgoKClIKClIKmpoKCpoKCgpSCgoKClJSCgpSCgpSCpqLYkoKCxqS0goKC/oKCxoKC6qKmooKClJSCpIKCpILIgoKClJSkgoKkgsjCgoKClJSCgoLGpIKkgoKkgtqCgoKUlKSkgoKkgsiCgoKUlKSCgqSCyAAAFIKCgpSUgoKmpILc0oKCgpSUgoKUgoLGgoKUpLSCgpSCyILawoKCgoKCgoKChJSmooKCgoKCgoKCgoKU7oimgg==", "251-259:1;364-370:1;371-377:2", "", "71=Invoke/1/1/5;262=Itoa/1/1/1", "141:17,331:17,452:29,598:21,652:21,783:21,926:21")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/conn_go18.go", "conn_go18.cs", "ABIigoKCgoKUlIKogoKCpoCCxqiCgIK0qKKCyLS0tLSkgpSmgoKUgqaCgIK0goKUgqaCgIKCorTaqKyClNaCkrSSAAgKpqaUgoKUkKSCgoKmgoKCgoKogqiCgoKCgpSUgqiigIK0gqaCgpSCqIKAgoKiuoKUgtaCkgALDKaC", "98-122:1;123-130:2;144-144:1;200-213:1;214-219:2", "", "", "139:33,246:33", "178:50,179:9")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/connector.go", "connector.cs", "ADOOAaaClKQABRgACDQABiYABSIABhSmgpSkpKSkAAkggoKClK6CqoC2lpSClKQANb4EgqiCgoKUgoKCqIKCkoKCgqaCkLamgu6AgqSAgqSAgriCqJKCqIKUgoKClIKClAAGEIIAAhSCloKUloKCgpSogqaCpoKk2oKClILcpoKCmIKClKaCgoKCgpSapILGlKyygoKCgrjagpSCgsaCgpSogryCqIKCgrqCqIKohIKmgoKCgqaUgriCgoKUpKSCpPqmpqKCpoKCuIKClKaigoKUmIIADiKCpoKCgoKClIKUlKSCgoKCgoKUgoKUuIKClJTGgpSClIKUgpSClIKUgoKCgoKmlLSCgpSClLSCgoKigpSCgpSmgoKUtIKClOqEgoKClKiIgoKUpqqCqIKqgqqClIKUgpTGgrSCgpS0gpTqgpSospiClLSCxoKUgqSCgoKCyIKCtpSUgoKClIKCqoKClIKUlIKUgoKmqIKCgpSClJSmgoKCpoKmgoKSgsiCgoKmgpSCpoKmgoKmgg==", "538-538:1;706-713:1;714-720:2;1103-1111:1;1127-1131:1")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/copy.go", "copy.cs", "ABIggoKCABMssoKm3pSCgoKCpoKCgoKUlIKClJKkgrS0goKUgqSC6oKCgoKmgoKCpsiCpILagoKUgpSCgqaigoKCgoKCgpSWkoKUtILGgoKkgrSCgoLagqaCpqKCgoKqooKClKaigoKmooKCgoKUpoKmggACFKKClIKUgqaCgpSmmIKCgpSCuJSCgoKWpgACFKKClICCtICCpICCtoKUgoKCqKamooKUlIKmgoKCqIKCpoKUgpQ=")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/deprecated.go", "deprecated.cs", "ABtKgpSkpKSkpKSkpKSkpKSkpKSkpK4AASKigoKCAAISooKCgoKCprKCgpSCgoKUlA==")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/encode.go", "encode.cs", "ABIigpS0uIKUpKSClIKUpIKUpKS0uIKUpKTYgpSkpKSktMyCgqaCgoKCgoKCpoKUpIKClKSkpLS0pIKClKqCgpSkqoKUpKSCpKSkpLS4goKWgoKCgoKmgqiCgqS0tLS0xqaClIKCAAAQgoKCggADEoKCgoKUuIKClIIAARAABjqCgpSClIKCqIKugpSClKSClKSCgpSugqiChIKWgqaogqqkgoKCgoKUqIKEgoKCqIKUgoKUgpiCgoKUgqamooKCgoI=")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/error.go", "error.cs", "ACr+AaKCgoKUtLS0tLS0tLS0tLS0tLS0tMaolpSCgoKCgoKCgpTKgpSugoKCgoKCgoKUgoKUgoKmgoKCgpSClIKClIKegoKCpqaygoKCgoKClJSmgqiCgpSWgoKUgoK0gsamopTEtIK0goKUgsaC1oK6gpQ=", "269-275:1")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/krb.go", "krb.cs", "AAgkgg==")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/notice.go", "notice.cs", "AAgWggACFIIACxiCgoKUrIKClAACGoKCgpQ=")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/notify.go", "notify.cs", "ABcuooKCggACEoIACxiCgoKUrIKClAACGoKCgpQACxwACx6CpoKCgqbukgACEqSUgoKCgoKUpqKqgpSUtLS0tgACEKKCgoKCppgABxSClMaEyoSU6oLG3qIAARiCgpSCmJasgqiCqIKqgoKClIKUrqSCqriCAAIcooKUlIKGhoKUgoKogoKGgoKClJaClqiClrbcooKCgpSChqqCqpYACkCCABZggqiCAAgSgpKsggACJKKCgoKugoKmAAAQgoK4goKEgrgAAhSigpSCqoKCpoiCgrqCrqKClIKmiIKCuoKqooKUgpSCpqqigpakgsa2goKCqoKCkoaCgoKsgpSCpgACEIK0gsjMooKUpqKCgoKmlIKCgqaCgoKmgoKsooKUgqaClJaUpoKCvKKYgoKCgpSCpoKCgoK4gpSCpoKUgoKClKaCgpSUuKKC", "675-696:1")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/quote.go", "quote.cs", "AAcmgoKClKqkgoKUgoIAAhqOjIKClpQ=")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/rows.go", "rows.cs", "ABUmlIIAEiqigIK2goLOgsbagqaCgpSmgqaygpSAgraCgoKUlLSCkoKmtIKCgpSkgoKClIKUgoKCgpSSgqakgoKk2oKCpoKClIKCqIKogqyCqoIACiCClKSkpKSkpKSkpMiCpoKUpKSkyLKUgoKCpA==")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/ssl.go", "ssl.cs", "ABcsAAMQgoKCgoKCpoKCgqaCgoKCpoKCgoKUAAIQggACEIKCgqaUqAABFIKCgoKCgtqCtLSCgsa2kqqCpoKClIKClAABEpSSgoKCgpSYgpSClAADEoKCkoIAARCGqIKUgpSCgoKUqIKUgoKCuJKCqIbMhIKmhIKmlIKClIKCgriClK6CgqaYgoKCgpSClIKCloKmgqqCooKClII=", "150-168:1;188-190:1;226-228:2;304-311:1")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/stmt.go", "stmt.cs", "ABgsgoKUgqaCgoKCgpSSgqaCgpSCgpSUgoKUgoKUlKaCtqKCpoKClNyCpqKCgpSClIKmgoKClIKCgqaCgoKClIKClIKUgsqUgoKUgoKClIKClKaC", "", "", "", "100:21")]
// </GoSourcePositionMaps>

namespace go.github.com.lib;

using static go.github.com.lib.pq_package;
using context = go.context_package;
using driver = go.database.sql.driver_package;
using net = go.net_package;
using oid = go.github.com.lib.pq.oid_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using reflect = go.reflect_package;
using time = go.time_package;
using ꓸꓸꓸstring = variadic<@string>;

[GoPackage("pq", ImportPath = "github.com/lib/pq")]
public static partial class pq_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial interface CheckNamedValue_type {}
    [GoBoxViews] [GoValueClone("scratch")] internal partial struct conn {}
    [GoBoxViews] internal partial struct copyin {}
    [GoBoxViews] internal partial struct copyin_mu {}
    [GoBoxViews] internal partial struct defaultDialer {}
    internal partial struct fieldDesc {}
    internal partial struct format {}
    internal partial struct message {}
    internal partial struct noRows {}
    internal partial struct parameterStatus {}
    internal partial struct readBuf {}
    [GoBoxViews] internal partial struct rows {}
    internal partial struct rowsHeader {}
    internal partial struct safeRetryError {}
    [GoBoxViews] internal partial struct stmt {}
    [GoBoxViews] internal partial struct syncErr {}
    internal partial struct transactionStatus {}
    internal partial struct writeBuf {}
    public partial interface ArrayDelimiter {}
    public partial interface Array_R0 {}
    public partial interface Dialer {}
    public partial interface DialerContext {}
    public partial interface GSS {}
    public partial interface PGError {}
    public partial struct BoolArray {}
    public partial struct ByteaArray {}
    public partial struct Config {}
    public partial struct ConfigMultihost {}
    public partial struct Connector {}
    public partial struct Driver {}
    public partial struct Error {}
    public partial struct Float32Array {}
    public partial struct Float64Array {}
    public partial struct GenericArray {}
    public partial struct Int32Array {}
    public partial struct Int64Array {}
    [GoBoxViews] public partial struct Listener {}
    [GoBoxViews] public partial struct ListenerConn {}
    public partial struct ListenerEventType {}
    public partial struct LoadBalanceHosts {}
    public partial struct NoticeHandlerConnector {}
    public partial struct Notification {}
    public partial struct NotificationHandlerConnector {}
    public partial struct ProtocolVersion {}
    public partial struct SSLMode {}
    public partial struct SSLNegotiation {}
    public partial struct SSLProtocolVersion {}
    public partial struct StringArray {}
    public partial struct TargetSessionAttrs {}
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
    [GoInit] internal static void initᴛᴛimportꓸbufio() => builtin.initPackage(typeof(bufio_package));
    [GoInit] internal static void initᴛᴛimportꓸbytes() => builtin.initPackage(typeof(bytes_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸmd5() => builtin.initPackage(typeof(crypto.md5_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha256() => builtin.initPackage(typeof(crypto.sha256_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsql() => builtin.initPackage(typeof(database.sql_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsqlꓸdriver() => builtin.initPackage(typeof(database.sql.driver_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸhex() => builtin.initPackage(typeof(encoding.hex_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸpem() => builtin.initPackage(typeof(encoding.pem_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸpgpass() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.pgpass_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸpgservice() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.pgservice_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸpqtime() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.pqtime_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸpqutil() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.pqutil_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸproto() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.proto_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸoid() => builtin.initPackage(typeof(go.github.com.lib.pq.oid_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸpqerror() => builtin.initPackage(typeof(go.github.com.lib.pq.pqerror_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸscram() => builtin.initPackage(typeof(go.github.com.lib.pq.scram_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸrand() => builtin.initPackage(typeof(go.math.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸnetip() => builtin.initPackage(typeof(go.net.netip_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸsyncꓸatomic() => builtin.initPackage(typeof(go.sync.atomic_package));
    [GoInit] internal static void initᴛᴛimportꓸtime() => builtin.initPackage(typeof(time_package));
    [GoInit] internal static void initᴛᴛimportꓸunicode() => builtin.initPackage(typeof(unicode_package));
    [GoInit] internal static void initᴛᴛimportꓸunicodeꓸutf8() => builtin.initPackage(typeof(go.unicode.utf8_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(pq_package.BoolArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛBoolArray;
[GoMethodHost(typeof(pq_package.ByteaArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛByteaArray;
[GoMethodHost(typeof(pq_package.Config)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛConfig;
[GoMethodHost(typeof(pq_package.Connector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛConnector;
[GoMethodHost(typeof(pq_package.Driver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛDriver;
[GoMethodHost(typeof(pq_package.Error)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛError;
[GoMethodHost(typeof(pq_package.Float32Array)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛFloat32Array;
[GoMethodHost(typeof(pq_package.Float64Array)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛFloat64Array;
[GoMethodHost(typeof(pq_package.GenericArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛGenericArray;
[GoMethodHost(typeof(pq_package.Int32Array)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛInt32Array;
[GoMethodHost(typeof(pq_package.Int64Array)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛInt64Array;
[GoMethodHost(typeof(pq_package.Listener)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛListener;
[GoMethodHost(typeof(pq_package.ListenerConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛListenerConn;
[GoMethodHost(typeof(pq_package.ListenerEventType)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛListenerEventType;
[GoMethodHost(typeof(pq_package.NoticeHandlerConnector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛNoticeHandlerConnector;
[GoMethodHost(typeof(pq_package.NotificationHandlerConnector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛNotificationHandlerConnector;
[GoMethodHost(typeof(pq_package.ProtocolVersion)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛProtocolVersion;
[GoMethodHost(typeof(pq_package.SSLMode)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛSSLMode;
[GoMethodHost(typeof(pq_package.SSLProtocolVersion)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛSSLProtocolVersion;
[GoMethodHost(typeof(pq_package.StringArray)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛStringArray;
[GoMethodHost(typeof(pq_package.conn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛconn;
[GoMethodHost(typeof(pq_package.copyin)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛcopyin;
[GoMethodHost(typeof(pq_package.defaultDialer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛdefaultDialer;
[GoMethodHost(typeof(pq_package.fieldDesc)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛfieldDesc;
[GoMethodHost(typeof(pq_package.noRows)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛnoRows;
[GoMethodHost(typeof(pq_package.readBuf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛreadBuf;
[GoMethodHost(typeof(pq_package.rows)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛrows;
[GoMethodHost(typeof(pq_package.safeRetryError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛsafeRetryError;
[GoMethodHost(typeof(pq_package.stmt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛstmt;
[GoMethodHost(typeof(pq_package.syncErr)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛsyncErr;
[GoMethodHost(typeof(pq_package.transactionStatus)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛtransactionStatus;
[GoMethodHost(typeof(pq_package.writeBuf)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqᴛwriteBuf;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class pqᴛBoolArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref BoolArray a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref BoolArray a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this BoolArray a) => pq_package.Value⁔(a);
}
partial class pqᴛByteaArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref ByteaArray a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref ByteaArray a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this ByteaArray a) => pq_package.Value⁔(a);
}
partial class pqᴛConfig {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static Config Clone(this Config cfg) => pq_package.Clone⁔(cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<Config> hosts(this Config cfg) => pq_package.hosts⁔(cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, @string) network(this Config cfg) => pq_package.network⁔(cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error fromEnv(this ж<Config> Ꮡcfg, slice<@string> env) => pq_package.fromEnv⁔(Ꮡcfg, env);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error fromDSN(this ж<Config> Ꮡcfg, @string dsn) => pq_package.fromDSN⁔(Ꮡcfg, dsn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error fromService(this ж<Config> Ꮡcfg) => pq_package.fromService⁔(Ꮡcfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error setFromTag(this ж<Config> Ꮡcfg, map<@string, @string> o, @string tag, bool service) => pq_package.setFromTag⁔(Ꮡcfg, o, tag, service);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isset(this Config cfg, @string name) => pq_package.isset⁔(cfg, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static map<@string, @string> tomap(this Config cfg) => pq_package.tomap⁔(cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @string(this Config cfg) => pq_package.string⁔(cfg);
}
partial class pqᴛConnector {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<conn>, error) open(this ref Connector c, context.Context ctx) => pq_package.open⁔(ref c, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driver.Conn, error) Connect(this ref Connector c, context.Context ctx) => pq_package.Connect⁔(ref c, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Dialer(this ref Connector c, Dialer dialer) => pq_package.Dialer⁔(ref c, dialer);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static driver.Driver Driver(this ref Connector c) => pq_package.Driver⁔(ref c);
}
partial class pqᴛDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driver.Conn, error) Open(this Driver d, @string name) => pq_package.Open⁔(d, name);
}
partial class pqᴛError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string /*v*/ Get(this ref Error e, byte k) => pq_package.Get⁔(ref e, k);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Fatal(this ref Error e) => pq_package.Fatal⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string SQLState(this ref Error e) => pq_package.SQLState⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref Error e) => pq_package.Error⁔(ref e);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string ErrorWithDetail(this ref Error e) => pq_package.ErrorWithDetail⁔(ref e);
}
partial class pqᴛFloat32Array {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Float32Array a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref Float32Array a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this Float32Array a) => pq_package.Value⁔(a);
}
partial class pqᴛFloat64Array {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Float64Array a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref Float64Array a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this Float64Array a) => pq_package.Value⁔(a);
}
partial class pqᴛGenericArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (reflect.Type, Func<slice<byte>, reflect.Value, error>, @string) evaluateDestination(this GenericArray _, reflect.Type rt) => pq_package.evaluateDestination⁔(_, rt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this GenericArray a, any src) => pq_package.Scan⁔(a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this GenericArray a, slice<byte> src, reflect.Value dv) => pq_package.scanBytes⁔(a, src, dv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this GenericArray a) => pq_package.Value⁔(a);
}
partial class pqᴛInt32Array {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Int32Array a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref Int32Array a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this Int32Array a) => pq_package.Value⁔(a);
}
partial class pqᴛInt64Array {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref Int64Array a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref Int64Array a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this Int64Array a) => pq_package.Value⁔(a);
}
partial class pqᴛListener {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static /*<-*/channel<ж<Notification>> NotificationChannel(this ref Listener l) => pq_package.NotificationChannel⁔(ref l);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Listen(this ж<Listener> Ꮡl, @string Δchannel) => pq_package.Listen⁔(Ꮡl, Δchannel);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Unlisten(this ж<Listener> Ꮡl, @string Δchannel) => pq_package.Unlisten⁔(Ꮡl, Δchannel);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error UnlistenAll(this ж<Listener> Ꮡl) => pq_package.UnlistenAll⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Ping(this ж<Listener> Ꮡl) => pq_package.Ping⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error disconnectCleanup(this ж<Listener> Ꮡl) => pq_package.disconnectCleanup⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error resync(this ж<Listener> Ꮡl, ж<ListenerConn> Ꮡcn, /*<-*/channel<ж<Notification>> notificationChan) => pq_package.resync⁔(Ꮡl, Ꮡcn, notificationChan);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool closed(this ж<Listener> Ꮡl) => pq_package.closed⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error connect(this ж<Listener> Ꮡl) => pq_package.connect⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Close(this ж<Listener> Ꮡl) => pq_package.Close⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void emitEvent(this ref Listener l, ListenerEventType @event, error err) => pq_package.emitEvent⁔(ref l, @event, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void listenerConnLoop(this ж<Listener> Ꮡl) => pq_package.listenerConnLoop⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void listenerMain(this ж<Listener> Ꮡl) => pq_package.listenerMain⁔(Ꮡl);
}
partial class pqᴛListenerConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error acquireSenderLock(this ж<ListenerConn> Ꮡl) => pq_package.acquireSenderLock⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void releaseSenderLock(this ж<ListenerConn> Ꮡl) => pq_package.releaseSenderLock⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool setState(this ж<ListenerConn> Ꮡl, int32 newState) => pq_package.setState⁔(Ꮡl, newState);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ listenerConnLoop(this ж<ListenerConn> Ꮡl) => pq_package.listenerConnLoop⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void listenerConnMain(this ж<ListenerConn> Ꮡl) => pq_package.listenerConnMain⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) Listen(this ж<ListenerConn> Ꮡl, @string Δchannel) => pq_package.Listen⁔(Ꮡl, Δchannel);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) Unlisten(this ж<ListenerConn> Ꮡl, @string Δchannel) => pq_package.Unlisten⁔(Ꮡl, Δchannel);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool, error) UnlistenAll(this ж<ListenerConn> Ꮡl) => pq_package.UnlistenAll⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Ping(this ж<ListenerConn> Ꮡl) => pq_package.Ping⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ sendSimpleQuery(this ж<ListenerConn> Ꮡl, @string q) => pq_package.sendSimpleQuery⁔(Ꮡl, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (bool executed, error err) ExecSimpleQuery(this ж<ListenerConn> Ꮡl, @string q) => pq_package.ExecSimpleQuery⁔(Ꮡl, q);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static error Close(this ж<ListenerConn> Ꮡl) => pq_package.Close⁔(Ꮡl);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Err(this ref ListenerConn l) => pq_package.Err⁔(ref l);
}
partial class pqᴛListenerEventType {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string String(this ListenerEventType l) => pq_package.String⁔(l);
}
partial class pqᴛNoticeHandlerConnector {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static driver.Driver Driver(this NoticeHandlerConnector recvᴛ) => pq_package.Driver⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (driver.Conn, error) Connect(this ref NoticeHandlerConnector n, context.Context ctx) => pq_package.Connect⁔(ref n, ctx);
}
partial class pqᴛNotificationHandlerConnector {
    [global::go.GoPromoted(Depth = 1)] [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static driver.Driver Driver(this NotificationHandlerConnector recvᴛ) => pq_package.Driver⁔(recvᴛ);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (driver.Conn, error) Connect(this ref NotificationHandlerConnector n, context.Context ctx) => pq_package.Connect⁔(ref n, ctx);
}
partial class pqᴛProtocolVersion {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint proto(this ProtocolVersion p) => pq_package.proto⁔(p);
}
partial class pqᴛSSLMode {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool useSSL(this SSLMode s) => pq_package.useSSL⁔(s);
}
partial class pqᴛSSLProtocolVersion {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static uint16 tlsconf(this SSLProtocolVersion s) => pq_package.tlsconf⁔(s);
}
partial class pqᴛStringArray {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Scan(this ref StringArray a, any src) => pq_package.Scan⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error scanBytes(this ref StringArray a, slice<byte> src) => pq_package.scanBytes⁔(ref a, src);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this StringArray a) => pq_package.Value⁔(a);
}
partial class pqᴛconn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<writeBuf> writeBuf(this ref conn cn, proto.RequestCode b) => pq_package.writeBuf⁔(ref cn, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool, error) getBool(this ж<conn> Ꮡcn, @string query) => pq_package.getBool⁔(Ꮡcn, query);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error checkTSA(this ж<conn> Ꮡcn, TargetSessionAttrs tsa) => pq_package.checkTSA⁔(Ꮡcn, tsa);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool isInTransaction(this ref conn cn) => pq_package.isInTransaction⁔(ref cn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error checkIsInTransaction(this ж<conn> Ꮡcn, bool intxn) => pq_package.checkIsInTransaction⁔(Ꮡcn, intxn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error err) Begin(this ж<conn> Ꮡcn) => pq_package.Begin⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error err) begin(this ж<conn> Ꮡcn, @string mode) => pq_package.begin⁔(Ꮡcn, mode);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void closeTxn(this ref conn cn) => pq_package.closeTxn⁔(ref cn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Commit(this ж<conn> Ꮡcn) => pq_package.Commit⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Rollback(this ж<conn> Ꮡcn) => pq_package.Rollback⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ rollback(this ж<conn> Ꮡcn) => pq_package.rollback⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string gname(this ref conn cn) => pq_package.gname⁔(ref cn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result res, @string commandTag, error resErr) simpleExec(this ж<conn> Ꮡcn, @string q) => pq_package.simpleExec⁔(Ꮡcn, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<rows>, error) simpleQuery(this ж<conn> Ꮡcn, @string q) => pq_package.simpleQuery⁔(Ꮡcn, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<stmt>, error) prepareTo(this ж<conn> Ꮡcn, @string q, @string stmtName) => pq_package.prepareTo⁔(Ꮡcn, q, stmtName);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) Prepare(this ж<conn> Ꮡcn, @string q) => pq_package.Prepare⁔(Ꮡcn, q);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error Close(this ж<conn> Ꮡcn) => pq_package.Close⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error CheckNamedValue(this ref conn cn, ж<driver.NamedValue> Ꮡnv) => pq_package.CheckNamedValue⁔(ref cn, Ꮡnv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) Query(this ж<conn> Ꮡcn, @string query, slice<driverꓸValue> args) => pq_package.Query⁔(Ꮡcn, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<rows>, error) query(this ж<conn> Ꮡcn, @string query, slice<driver.NamedValue> args) => pq_package.query⁔(Ꮡcn, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ж<conn> Ꮡcn, @string query, slice<driverꓸValue> args) => pq_package.Exec⁔(Ꮡcn, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error send(this ref conn cn, ж<writeBuf> Ꮡm) => pq_package.send⁔(ref cn, Ꮡm);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error sendStartupPacket(this ref conn cn, ж<writeBuf> Ꮡm) => pq_package.sendStartupPacket⁔(ref cn, Ꮡm);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error sendSimpleMessage(this ref conn cn, proto.RequestCode typ) => pq_package.sendSimpleMessage⁔(ref cn, typ);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error saveMessage(this ж<conn> Ꮡcn, proto.ResponseCode typ, ж<readBuf> Ꮡbuf) => pq_package.saveMessage⁔(Ꮡcn, typ, Ꮡbuf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (proto.ResponseCode, error) recvMessage(this ж<conn> Ꮡcn, ж<readBuf> Ꮡr) => pq_package.recvMessage⁔(Ꮡcn, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (proto.ResponseCode, ж<readBuf>, error) recv(this ж<conn> Ꮡcn) => pq_package.recv⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (proto.ResponseCode, error) recv1Buf(this ж<conn> Ꮡcn, ж<readBuf> Ꮡr) => pq_package.recv1Buf⁔(Ꮡcn, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (proto.ResponseCode, ж<readBuf>, error) recv1(this ж<conn> Ꮡcn) => pq_package.recv1⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error ssl(this ref conn cn, Config cfg, SSLMode mode) => pq_package.ssl⁔(ref cn, cfg, mode);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error startup(this ж<conn> Ꮡcn, Config cfg) => pq_package.startup⁔(Ꮡcn, cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error auth(this ж<conn> Ꮡcn, ж<readBuf> Ꮡr, Config cfg) => pq_package.auth⁔(Ꮡcn, Ꮡr, cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, @string, error) parseComplete(this ж<conn> Ꮡcn, @string commandTag) => pq_package.parseComplete⁔(Ꮡcn, commandTag);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error sendBinaryParameters(this ref conn cn, ж<writeBuf> Ꮡb, slice<driver.NamedValue> args) => pq_package.sendBinaryParameters⁔(ref cn, Ꮡb, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error sendBinaryModeQuery(this ref conn cn, @string query, slice<driver.NamedValue> args) => pq_package.sendBinaryModeQuery⁔(ref cn, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void processParameterStatus(this ref conn cn, ж<readBuf> Ꮡr) => pq_package.processParameterStatus⁔(ref cn, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void processReadyForQuery(this ref conn cn, ж<readBuf> Ꮡr) => pq_package.processReadyForQuery⁔(ref cn, Ꮡr);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readReadyForQuery(this ж<conn> Ꮡcn) => pq_package.readReadyForQuery⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readParseResponse(this ж<conn> Ꮡcn) => pq_package.readParseResponse⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<oid.Oid> paramTyps, slice<@string> colNames, slice<fieldDesc> colTyps, error) readStatementDescribeResponse(this ж<conn> Ꮡcn) => pq_package.readStatementDescribeResponse⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (rowsHeader, error) readPortalDescribeResponse(this ж<conn> Ꮡcn) => pq_package.readPortalDescribeResponse⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readBindResponse(this ж<conn> Ꮡcn) => pq_package.readBindResponse⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error postExecuteWorkaround(this ж<conn> Ꮡcn) => pq_package.postExecuteWorkaround⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result res, @string commandTag, error resErr) readExecuteResponse(this ж<conn> Ꮡcn, @string protocolState) => pq_package.readExecuteResponse⁔(Ꮡcn, protocolState);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error ResetSession(this ж<conn> Ꮡcn, context.Context ctx) => pq_package.ResetSession⁔(Ꮡcn, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsValid(this ж<conn> Ꮡcn) => pq_package.IsValid⁔(Ꮡcn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (driver.Rows, error) QueryContext(this ж<conn> Ꮡcn, context.Context ctx, @string query, slice<driver.NamedValue> args) => pq_package.QueryContext⁔(Ꮡcn, ctx, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ж<conn> Ꮡcn, context.Context ctx, @string query, slice<driver.NamedValue> args) => pq_package.ExecContext⁔(Ꮡcn, ctx, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) PrepareContext(this ж<conn> Ꮡcn, context.Context ctx, @string query) => pq_package.PrepareContext⁔(Ꮡcn, ctx, query);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) BeginTx(this ж<conn> Ꮡcn, context.Context ctx, driver.TxOptions opts) => pq_package.BeginTx⁔(Ꮡcn, ctx, opts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Ping(this ж<conn> Ꮡcn, context.Context ctx) => pq_package.Ping⁔(Ꮡcn, ctx);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static Action watchCancel(this ж<conn> Ꮡcn, context.Context ctx) => pq_package.watchCancel⁔(Ꮡcn, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error cancel(this ж<conn> Ꮡcn, context.Context ctx) => pq_package.cancel⁔(Ꮡcn, ctx);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (driver.Stmt, error resErr) prepareCopyIn(this ж<conn> Ꮡcn, @string q) => pq_package.prepareCopyIn⁔(Ꮡcn, q);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error handleError(this ж<conn> Ꮡcn, error reported, params ꓸꓸꓸstring queryʗp) => pq_package.handleError⁔(Ꮡcn, reported, queryʗp);
}
partial class pqᴛcopyin {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error flush(this ref copyin ci, slice<byte> buf) => pq_package.flush⁔(ref ci, buf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void resploop(this ж<copyin> Ꮡci) => pq_package.resploop⁔(Ꮡci);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setBad(this ref copyin ci, error err) => pq_package.setBad⁔(ref ci, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error getBad(this ref copyin ci) => pq_package.getBad⁔(ref ci);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error err(this ж<copyin> Ꮡci) => pq_package.err⁔(Ꮡci);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setError(this ж<copyin> Ꮡci, error err) => pq_package.setError⁔(Ꮡci, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void setResult(this ж<copyin> Ꮡci, driver.Result result) => pq_package.setResult⁔(Ꮡci, result);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.Result getResult(this ж<copyin> Ꮡci) => pq_package.getResult⁔(Ꮡci);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumInput(this ref copyin ci) => pq_package.NumInput⁔(ref ci);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows r, error err) Query(this ref copyin ci, slice<driverꓸValue> v) => pq_package.Query⁔(ref ci, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ж<copyin> Ꮡci, slice<driverꓸValue> v) => pq_package.Exec⁔(Ꮡci, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) CopyData(this ж<copyin> Ꮡci, context.Context ctx, @string line) => pq_package.CopyData⁔(Ꮡci, ctx, line);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<copyin> Ꮡci) => pq_package.Close⁔(Ꮡci);
}
partial class pqᴛdefaultDialer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) Dial(this defaultDialer dʗp, @string network, @string address) => pq_package.Dial⁔(dʗp, network, address);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) DialTimeout(this defaultDialer d, @string network, @string address, time.Duration timeout) => pq_package.DialTimeout⁔(d, network, address, timeout);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (net.Conn, error) DialContext(this defaultDialer dʗp, context.Context ctx, @string network, @string address) => pq_package.DialContext⁔(dʗp, ctx, network, address);
}
partial class pqᴛfieldDesc {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Type Type(this fieldDesc fd) => pq_package.Type⁔(fd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Name(this fieldDesc fd) => pq_package.Name⁔(fd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64 length, bool ok) Length(this fieldDesc fd) => pq_package.Length⁔(fd);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64 precision, int64 scale, bool ok) PrecisionScale(this fieldDesc fd) => pq_package.PrecisionScale⁔(fd);
}
partial class pqᴛnoRows {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) LastInsertId(this noRows _) => pq_package.LastInsertId⁔(_);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) RowsAffected(this noRows _) => pq_package.RowsAffected⁔(_);
}
partial class pqᴛreadBuf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint /*n*/ int32(this ref readBuf b) => pq_package.int32⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static oid.Oid /*n*/ oid(this ref readBuf b) => pq_package.oid⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint /*n*/ int16(this ref readBuf b) => pq_package.int16⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string @string(this ref readBuf b) => pq_package.string⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> /*v*/ next(this ref readBuf b, nint n) => pq_package.next⁔(ref b, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static byte @byte(this ref readBuf b) => pq_package.byte⁔(ref b);
}
partial class pqᴛrows {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ж<rows> Ꮡrs) => pq_package.Close⁔(Ꮡrs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> Columns(this ref rows rs) => pq_package.Columns⁔(ref rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.Result Result(this ref rows rs) => pq_package.Result⁔(ref rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string Tag(this ref rows rs) => pq_package.Tag⁔(ref rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*resErr*/ Next(this ж<rows> Ꮡrs, slice<driverꓸValue> dest) => pq_package.Next⁔(Ꮡrs, dest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool HasNextResultSet(this ref rows rs) => pq_package.HasNextResultSet⁔(ref rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error NextResultSet(this ref rows rs) => pq_package.NextResultSet⁔(ref rs);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Type ColumnTypeScanType(this ref rows rs, nint index) => pq_package.ColumnTypeScanType⁔(ref rs, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string ColumnTypeDatabaseTypeName(this ref rows rs, nint index) => pq_package.ColumnTypeDatabaseTypeName⁔(ref rs, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64 length, bool ok) ColumnTypeLength(this ref rows rs, nint index) => pq_package.ColumnTypeLength⁔(ref rs, index);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64 precision, int64 scale, bool ok) ColumnTypePrecisionScale(this ref rows rs, nint index) => pq_package.ColumnTypePrecisionScale⁔(ref rs, index);
}
partial class pqᴛsafeRetryError {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static @string Error(this ref safeRetryError se) => pq_package.Error⁔(ref se);
}
partial class pqᴛstmt {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (driver.Rows, error) QueryContext(this ж<stmt> Ꮡst, context.Context ctx, slice<driver.NamedValue> args) => pq_package.QueryContext⁔(Ꮡst, ctx, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ж<stmt> Ꮡst, context.Context ctx, slice<driver.NamedValue> args) => pq_package.ExecContext⁔(Ꮡst, ctx, args);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static Action watchCancel(this ж<stmt> Ꮡst, context.Context ctx) => pq_package.watchCancel⁔(Ꮡst, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error cancel(this ref stmt st, context.Context ctx) => pq_package.cancel⁔(ref st, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref stmt st) => pq_package.Close⁔(ref st);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows r, error err) Query(this ж<stmt> Ꮡst, slice<driverꓸValue> v) => pq_package.Query⁔(Ꮡst, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<rows>, error) query(this ж<stmt> Ꮡst, slice<driver.NamedValue> v) => pq_package.query⁔(Ꮡst, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ж<stmt> Ꮡst, slice<driverꓸValue> v) => pq_package.Exec⁔(Ꮡst, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error exec(this ж<stmt> Ꮡst, slice<driver.NamedValue> v) => pq_package.exec⁔(Ꮡst, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumInput(this ref stmt st) => pq_package.NumInput⁔(ref st);
}
partial class pqᴛsyncErr {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error get(this ж<syncErr> Ꮡe) => pq_package.get⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error getForNext(this ж<syncErr> Ꮡe) => pq_package.getForNext⁔(Ꮡe);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void set(this ж<syncErr> Ꮡe, error err) => pq_package.set⁔(Ꮡe, err);
}
partial class pqᴛtransactionStatus {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string String(this transactionStatus s) => pq_package.String⁔(s);
}
partial class pqᴛwriteBuf {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void int32(this ref writeBuf b, nint n) => pq_package.int32⁔(ref b, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void int16(this ref writeBuf b, nint n) => pq_package.int16⁔(ref b, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @string(this ref writeBuf b, @string s) => pq_package.string⁔(ref b, s);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void @byte(this ref writeBuf b, proto.RequestCode c) => pq_package.byte⁔(ref b, c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void bytes(this ref writeBuf b, slice<byte> v) => pq_package.bytes⁔(ref b, v);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> wrap(this ref writeBuf b) => pq_package.wrap⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void next(this ref writeBuf b, proto.RequestCode c) => pq_package.next⁔(ref b, c);
}
// </MethodForwarders>
