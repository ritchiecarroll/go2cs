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
using reflect = go.reflect_package;
using rsa = go.crypto.rsa_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.go_sql_driver.mysql_package;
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
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
[assembly: GoImplement<MySQLDriver, go.database.sql.driver_package.Driver>(Pointer = true)]
[assembly: GoImplement<MySQLError, error>(Pointer = true)]
[assembly: GoImplement<NopLogger, Logger>(Pointer = true)]
[assembly: GoImplement<binaryRows, go.database.sql.driver_package.Rows>(Pointer = true)]
[assembly: GoImplement<bytes_package.Buffer, io_package.Writer>(Pointer = true)]
[assembly: GoImplement<bytes_package.Reader, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<connector, go.database.sql.driver_package.Connector>(Pointer = true)]
[assembly: GoImplement<converter, go.database.sql.driver_package.ValueConverter>]
[assembly: GoImplement<log_package.Logger, Logger>(Pointer = true)]
[assembly: GoImplement<mysqlConn, go.database.sql.driver_package.Conn>(Pointer = true)]
[assembly: GoImplement<mysqlConn, go.database.sql.driver_package.SessionResetter>(Pointer = true)]
[assembly: GoImplement<mysqlConn, go.database.sql.driver_package.Validator>(Pointer = true)]
[assembly: GoImplement<mysqlResult, go.database.sql.driver_package.Result>(Pointer = true)]
[assembly: GoImplement<mysqlStmt, go.database.sql.driver_package.Stmt>(Pointer = true)]
[assembly: GoImplement<mysqlTx, go.database.sql.driver_package.Tx>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Closer>(Pointer = true)]
[assembly: GoImplement<os_package.File, io_package.Reader>(Pointer = true)]
[assembly: GoImplement<textRows, go.database.sql.driver_package.Rows>(Pointer = true)]
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// The struct types whose fields this package reaches through a pointer, as Go spells it, `p.f`:
// go2cs-gen emits a field property on the pointer for each of their fields.
[assembly: GoFieldAccess(typeof(Config))]
[assembly: GoFieldAccess(typeof(MySQLError))]
[assembly: GoFieldAccess(typeof(atomicError))]
[assembly: GoFieldAccess(typeof(binaryRows))]
[assembly: GoFieldAccess(typeof(compIO))]
[assembly: GoFieldAccess(typeof(connector))]
[assembly: GoFieldAccess(typeof(go.crypto.rsa_package.PublicKey))]
[assembly: GoFieldAccess(typeof(go.crypto.tls_package.Config))]
[assembly: GoFieldAccess(typeof(go.encoding.pem_package.Block))]
[assembly: GoFieldAccess(typeof(mysqlConn))]
[assembly: GoFieldAccess(typeof(mysqlStmt))]
[assembly: GoFieldAccess(typeof(textRows))]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/auth.go", "auth.cs", "ACB2goKCpoKogoKClKaigoKUggAIGIIABRKCgpSoooKUgpSEgqaCgoKogpSogpSClJSCgqaCgqaogoKogoKYgoKWgoKCloKUqIKCqoKClIKClIKCgpSCpqaCgoKCgpSCqIaUgoKUlIKCgoKCgqaUgoKCgoKCgqaUpqKCgpTWgpSCpoKUgpqCpoKYpoKYgqaCmISmgoSogqaClKaCyKSCgqiGgpamlIKClIKogoKogriYlKSUgsiEgoKmgoSCgpSCgoKmgqaCqIKClIKClKiCgqam1tiUpIKCpoKCqIKClNim")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/buffer.go", "buffer.cs", "ABhEgsyCqIKohJaEmIK6gpSCgpSCppSCgpSmvIKCgq6CgqiCpoKCqKyCgpSugoKUqIKC")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/collations.go", "collations.cs", "AA8wAJEBygM=")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/compress.go", "compress.cs", "ABYwgqaUgoKUyqKCgpSCgqaCgriCgoKmgoKCgpSCggAHEILKgqaigoKmgqaigoKUloKCgoKugqaUgoKqgoKogoKClIKmAAUQooKClIKCgpSCloKClIKCmIKCgoK4gIakpqqCgoKCzIKClII=", "26-26:1;29-35:2")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/conncheck.go", "conncheck.cs", "ABEolIKUgoKUgoKmgoKClLS0tLSUgqY=", "34-48:1")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/connection.go", "connection.cs", "ADdsooKCgoKUgqamgoKCoqamgoKCoqamgoKoioKCurKUgoSClJSCgqaCpqqCgpSmgqaigpSCgpSUgoKUpqSClIKogoLeooKogoKClIK+goKClJSmooKWgoSCprqCgoKCuIKCgqaC3KayggAGEgAKGoKCgpSCgoKCgoKUgoKCgoKUlILGgoaCxoLGhIKCgqbYgsaCgoKCgoLGgoKCgoKCxoLGgoKUgoKUgoKCppS0tLSClMaClIKCgpTGgpTGgpSClNiClNamgpTGgoKCxpSCgpSmooKUgoKWgoKUpoKCgpSoooSCqIKCpoSCqIK4poK2opSClIKCloKClJaCgqiCgoKmgpSClKSkyoKopIKCqIKCgoKUhIK4goaCpqiCgqiCgpS0/KKCpoKUlIKCpqiCgqaAgqSUgoKClIKCuKaigoKmgqaCgoKUgqaCgoKmgpSUpqKCpoKCgqamgsSmgoKCpoKmgoKClJKmooKCpoKUlKaihoKWgpaCloKmgoKmooKCgoKigoLmpsTm3LKC2qKCAAISgoKClIKClIKUgoK4qqKmgg==", "750-767:1")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/connector.go", "connector.cs", "ABw0gpaCgoKCgoKCooKCgqiAgICAgoKClIKCkJSmgoIABRCiloKCgoKCuu6WgoKCgqaClIKCgoKUgqaClJaCgrqCgoKUpJaCgoKmgqiChJKCgoKCpoKCgqiIgqiCgpSCloKCgpSCgoKUlIKogoSClJSCpoKCuoKCgqaqgg==", "45-52:1", "", "", "101:21")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/driver.go", "driver.cs", "AB1igoKCgpSCloKCgoKUnoIAAhCCgoKUgs6CgrqihoKUqIKCgpQ=", "73-75:1")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/dsn.go", "dsn.cs", "ACA6goKCACl4gu6oooKCgqaqgoKCuoKCgrqCgoIAAxaCgoKCuIKCgpSCgpSCyqaCgqiCqIKktLSkgqaC2LS0grSCguqCgoK4goKCuIKmpqKCgoKUlIKCrqKWgoKCgpSogoKCgoK6gpaUgoKmgqaCpoKmgqaCpoKmgqaCpoKmgqaCpoKmgqaCpoKmgqaCpoKmgqaCpoKmgqaCqIKCgpSCgriotJiCgoKCloaChoKCgqaUvIKEgoKUlIKmqoKCgpS4goKmuIKmgpSqooCAgICAgoKCqJaCgoKAgMqCgoKAgMqCgoKAgMqCgoKAgMqCgoKAgMqCgoKAgMqCgoKAgMq4toKCgoCAyoKCgoCAyoKCgoCAyoKAlIKCgMqCgoKAgMqCgoKAgMqCgoCAyoKCgMqCgoKAgMqCgoCAlLi4goKAyoKCgpSUgIKUgoKAgJTagoKAxoKCgMqCgoCAlLiCppKAxpCAgKSmgoKU", "117-120:1;125-128:1;133-136:1;147-151:1;479-690:1", "", "140=Set/1/1/1")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/errors.go", "errors.cs", "ABMogoKCgoKCgoKCgoKMlgAIFpiCgpSCAAgUgoKmpoKClA==")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/fields.go", "fields.cs", "ABAggpSkgpSkpKSkpKSkpIKUpKSClKSClKSClKSClKSkpKSkgpSkgoKClIKUpKSkgpSkgpSkgpSkgpSkpKTakpKSkpKSkpKSkpKSkpKSkpIACxqCpIKClJSmgoKUlKaCgpSUpoKClJSClKaClKaClKiClKaClKym")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/infile.go", "infile.cs", "ABtIgoSCppKogoKSAAIigoSCpoKqgoKCpoKCgtyygpSAhJSCgpSCgoKAgrampoKCgoKCgpSAgpaCgoLaypaCgoKCgoKCuIK6gpSAgqSWgqaC", "", "", "", "91:47,111:43")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/nulltime.go", "nulltime.cs", "ABVSooKCppSCpIKCpIKCpoKogoKU")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/packets.go", "packets.cs", "ABw8ooKCgqaoooKUgoK2hIKCgoKUgqiCloKEhIKClKaYhIKCgpSogoKCgpSCqISClIKGgqamuqKCgqaCgraCgoKWgqaCgoKClISClKaGgqaCgpSCAAMW8oKCpoKCqIIABRKWlpaCgpSCgpSmlIaEgoaChJQAARyCmIKUqIKCqIKCqKIAARqClIKWgqaClIKolqqsgoKClJaWloKCgoKChLyCgoKWlIK+hIKogoKClJSogpSWgpaCgqaCloKCgqioooKCgoKogq6klIKCqJaCgqaklIKCgqiWloKCpqSUgoKolpaCgq6CgoKomqamhJSCgpSCgoKUpsqigoKmgpSqpIKUgoKmlKamrJSClqqigqyaAAAUgqaUloKCqJSmgqyCAAQggq6igqqCgpqWmIKUgqiCgqqqooKCpoKCgqiCgqiCgpSWgoKClIKElKaCgpSogoKUloKClISUlJaCgpSWloKWgpaCloKWqICCpKqClIKmgoKugoaWgoKUgoKUlIKCqLyEgoKUgqaCgqaagpTItoKUyIKCtra0grimgoKCpqiigoKmpoKClKiigoKCppSogoSWgoKUAAcYgoKEgqiWlpyUqIKCnJqUlIKCqJaWloSCgoKUpqqigt6ClpaUgpSClJaCqJaWlpSClIKagoKChJSCgpSogpaCloKUpIKCgoKmgIKmlIKCtoKCtoKCxoKUgpTKgoKUgpaUgqaogoK2gpSClpSC2oKUgpSClIKCuJbGvIKCpoKmgoKqooKCgpSEgpaCuKiCgoKohIKEtoKCtIKClJSClqiClIaCgqiUgriClJSCtoKUlIK2gpSUgraCgoKUppSCtoKCtoKCAAMQgoKCgoKClIKmroKUlIK2goCktLTatLSCgpSktLTctoKClMrI")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/result.go", "result.cs", "ABxMgqaCpoKmgg==")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/rows.go", "rows.cs", "ACZMgoKmgoKCgpS4griCpoKugqaCgpSUgpSkpIKUpqaCpqKCgqaCgpSCqIKUgoKCuIKmgoKUpoKClIKogoKUpoKClIaChIKUpoKCgoKmgqa4goKCpoKmgoKCqJSmooKCpoKmgoKCqJQ=")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/statement.go", "statement.cs", "ABw0goymgoKmgqaCprKCpoKCloKCpoKWgoKmhISCpoK6griCpoKmgraCgpaCgqaWgoKCppSCgoKClJSClKaUpKTItgAEEoKCpoKCgpSCmoKUlIKWgpTGpKSkpKSkpNaktgABGoKGlA==")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/transaction.go", "transaction.cs", "ABIeooKUgoKClJSCgqaigpSCgoKUlIKC")]
[assembly: GoPositionMap("github.com/go-sql-driver/mysql@v1.10.0/utils.go", "utils.cs", "ACJygoKmgoKmgoKogoKClKaigoKUgqqylKSoroKClIKmgoKUgqaCgpSUgqaCgpSCpoKmgoKUgqaCgpSCpoKClIKmgpSCgpSkyIKSgoKClIKUpoKCgpSCgpSmgpKCgoKUgpimgoKUpoKUpAAHEAAKFgAOFqaCgqaCgpSClIKUgoKCgoKUgqaCgoKCgpSClIKCgoKCloaGmIKCpq7KgoKUgqaCgoKCgpSU3Li4ysoABxCGgpSClMaCgpSkxoKClKSEgoKCgsyClIKUgoKWgrqmhoKUlMqkxqaCgpSClIKUpoKoAAISgoKCpoKmgoKcgoKCgoKmgpSshIKCppaClKqEgoKmloKUqISCppaoqKioqIKUpoKmpIKmgoKqgoKEgoKUzIKCgoKCgoKogoKCgoKCgoKCgpSCpoKCqIKCgoKClIKClIKCgoKUgqaCgqiCgoKCgpSCgpSCgoKClIKmgoKogoKCgoKCgoKCgpSCpoKCAAUenAAGFIKogoSUpoKCgoSUlKaClKSkpKQ=", "", "", "214=Uint16/1/1/1;222=Uint16/1/1/1;233=Uint16/1/1/1,Uint32/1/1/7")]
// </GoSourcePositionMaps>

namespace go.github.com.go_sql_driver;

using static go.github.com.go_sql_driver.mysql_package;
using context = go.context_package;
using driver = go.database.sql.driver_package;
using reflect = go.reflect_package;
using rsa = go.crypto.rsa_package;
using ꓸꓸꓸOption = variadic<mysql_package.Option>;
using ꓸꓸꓸany = variadic<any>;

[GoPackage("mysql", ImportPath = "github.com/go-sql-driver/mysql")]
public static partial class mysql_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    internal partial struct atomicError {}
    [GoBoxViews] internal partial struct binaryRows {}
    internal partial struct buffer {}
    internal partial struct capabilityFlag {}
    [GoBoxViews] internal partial struct compIO {}
    internal partial struct connector {}
    internal partial struct converter {}
    internal partial struct extendedCapabilityFlag {}
    internal partial struct fieldFlag {}
    internal partial struct fieldType {}
    internal partial struct myRnd {}
    [GoBoxViews] internal partial struct mysqlConn {}
    internal partial struct mysqlField {}
    internal partial struct mysqlResult {}
    internal partial struct mysqlRows {}
    internal partial struct mysqlStmt {}
    internal partial struct mysqlTx {}
    internal partial struct noCopy {}
    internal partial struct okHandler {}
    internal partial struct resultSet {}
    internal partial struct statusFlag {}
    [GoBoxViews] internal partial struct textRows {}
    public partial interface Logger {}
    public partial interface Result {}
    public partial struct Config {}
    public partial struct MySQLDriver {}
    [GoValueClone("SQLState")] public partial struct MySQLError {}
    public partial struct NopLogger {}
    public partial struct NullTime {}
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
    [GoInit] internal static void initᴛᴛimportꓸcompressꓸzlib() => builtin.initPackage(typeof(compress.zlib_package));
    [GoInit] internal static void initᴛᴛimportꓸcontext() => builtin.initPackage(typeof(context_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrand() => builtin.initPackage(typeof(crypto.rand_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸrsa() => builtin.initPackage(typeof(crypto.rsa_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha1() => builtin.initPackage(typeof(crypto.sha1_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha256() => builtin.initPackage(typeof(crypto.sha256_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸsha512() => builtin.initPackage(typeof(crypto.sha512_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsql() => builtin.initPackage(typeof(database.sql_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsqlꓸdriver() => builtin.initPackage(typeof(database.sql.driver_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸjson() => builtin.initPackage(typeof(encoding.json_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸpem() => builtin.initPackage(typeof(encoding.pem_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfilippo_ioꓸedwards25519() => builtin.initPackage(typeof(filippo.io.edwards25519_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸlog() => builtin.initPackage(typeof(log_package));
    [GoInit] internal static void initᴛᴛimportꓸmaps() => builtin.initPackage(typeof(maps_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸmathꓸbig() => builtin.initPackage(typeof(go.math.big_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸnetꓸurl() => builtin.initPackage(typeof(go.net.url_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸreflect() => builtin.initPackage(typeof(reflect_package));
    [GoInit] internal static void initᴛᴛimportꓸruntime() => builtin.initPackage(typeof(runtime_package));
    [GoInit] internal static void initᴛᴛimportꓸslices() => builtin.initPackage(typeof(slices_package));
    [GoInit] internal static void initᴛᴛimportꓸsort() => builtin.initPackage(typeof(sort_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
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
[GoMethodHost(typeof(mysql_package.Config)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛConfig;
[GoMethodHost(typeof(mysql_package.MySQLDriver)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛMySQLDriver;
[GoMethodHost(typeof(mysql_package.MySQLError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛMySQLError;
[GoMethodHost(typeof(mysql_package.NopLogger)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛNopLogger;
[GoMethodHost(typeof(mysql_package.NullTime)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛNullTime;
[GoMethodHost(typeof(mysql_package.atomicError)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛatomicError;
[GoMethodHost(typeof(mysql_package.binaryRows)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛbinaryRows;
[GoMethodHost(typeof(mysql_package.buffer)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛbuffer;
[GoMethodHost(typeof(mysql_package.compIO)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛcompIO;
[GoMethodHost(typeof(mysql_package.connector)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛconnector;
[GoMethodHost(typeof(mysql_package.converter)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛconverter;
[GoMethodHost(typeof(mysql_package.myRnd)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmyRnd;
[GoMethodHost(typeof(mysql_package.mysqlConn)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmysqlConn;
[GoMethodHost(typeof(mysql_package.mysqlField)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmysqlField;
[GoMethodHost(typeof(mysql_package.mysqlResult)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmysqlResult;
[GoMethodHost(typeof(mysql_package.mysqlRows)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmysqlRows;
[GoMethodHost(typeof(mysql_package.mysqlStmt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmysqlStmt;
[GoMethodHost(typeof(mysql_package.mysqlTx)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛmysqlTx;
[GoMethodHost(typeof(mysql_package.noCopy)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛnoCopy;
[GoMethodHost(typeof(mysql_package.okHandler)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛokHandler;
[GoMethodHost(typeof(mysql_package.textRows)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class mysqlᴛtextRows;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class mysqlᴛConfig {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error Apply(this ж<Config> Ꮡc, params ꓸꓸꓸOption optsʗp) => mysql_package.Apply⁔(Ꮡc, optsʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static ж<Config> Clone(this ref Config cfg) => mysql_package.Clone⁔(ref cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error normalize(this ref Config cfg) => mysql_package.normalize⁔(ref cfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string FormatDSN(this ref Config cfg) => mysql_package.FormatDSN⁔(ref cfg);
}
partial class mysqlᴛMySQLDriver {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driver.Conn, error) Open(this MySQLDriver d, @string dsn) => mysql_package.Open⁔(d, dsn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driver.Connector, error) OpenConnector(this MySQLDriver d, @string dsn) => mysql_package.OpenConnector⁔(d, dsn);
}
partial class mysqlᴛMySQLError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static @string Error(this ref MySQLError me) => mysql_package.Error⁔(ref me);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static bool Is(this ref MySQLError me, error err) => mysql_package.Is⁔(ref me, err);
}
partial class mysqlᴛNopLogger {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Print(this ref NopLogger nl, params ꓸꓸꓸany _ʗp) => mysql_package.Print⁔(ref nl, _ʗp);
}
partial class mysqlᴛNullTime {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static error /*err*/ Scan(this ref NullTime nt, any value) => mysql_package.Scan⁔(ref nt, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (driverꓸValue, error) Value(this NullTime nt) => mysql_package.Value⁔(nt);
}
partial class mysqlᴛatomicError {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Set(this ж<atomicError> Ꮡae, error value) => mysql_package.Set⁔(Ꮡae, value);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Value(this ж<atomicError> Ꮡae) => mysql_package.Value⁔(Ꮡae);
}
partial class mysqlᴛbinaryRows {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readRow(this ref binaryRows rows, slice<driverꓸValue> dest) => mysql_package.readRow⁔(ref rows, dest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error NextResultSet(this ref binaryRows rows) => mysql_package.NextResultSet⁔(ref rows);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Next(this ref binaryRows rows, slice<driverꓸValue> dest) => mysql_package.Next⁔(ref rows, dest);
}
partial class mysqlᴛbuffer {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool busy(this ref buffer b) => mysql_package.busy⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint len(this ref buffer b) => mysql_package.len⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error fill(this ref buffer b, nint need, readerFunc r) => mysql_package.fill⁔(ref b, need, r);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<byte> readNext(this ref buffer b, nint need) => mysql_package.readNext⁔(ref b, need);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) takeBuffer(this ref buffer b, nint length) => mysql_package.takeBuffer⁔(ref b, length);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) takeSmallBuffer(this ref buffer b, nint length) => mysql_package.takeSmallBuffer⁔(ref b, length);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) takeCompleteBuffer(this ref buffer b) => mysql_package.takeCompleteBuffer⁔(ref b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void store(this ref buffer b, slice<byte> buf) => mysql_package.store⁔(ref b, buf);
}
partial class mysqlᴛcompIO {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void reset(this ref compIO c) => mysql_package.reset⁔(ref c);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) readNext(this ж<compIO> Ꮡc, nint need) => mysql_package.readNext⁔(Ꮡc, need);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readCompressedPacket(this ж<compIO> Ꮡc) => mysql_package.readCompressedPacket⁔(Ꮡc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) writePackets(this ж<compIO> Ꮡc, slice<byte> packets) => mysql_package.writePackets⁔(Ꮡc, packets);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) writeCompressedPacket(this ref compIO c, slice<byte> data, nint uncompressedLen) => mysql_package.writeCompressedPacket⁔(ref c, data, uncompressedLen);
}
partial class mysqlᴛconnector {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Conn, error) Connect(this ж<connector> Ꮡc, context.Context ctx) => mysql_package.Connect⁔(Ꮡc, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.Driver Driver(this ref connector c) => mysql_package.Driver⁔(ref c);
}
partial class mysqlᴛconverter {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driverꓸValue, error) ConvertValue(this converter c, any v) => mysql_package.ConvertValue⁔(c, v);
}
partial class mysqlᴛmyRnd {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static byte NextByte(this ref myRnd r) => mysql_package.NextByte⁔(ref r);
}
partial class mysqlᴛmysqlConn {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error sendEncryptedPassword(this ж<mysqlConn> Ꮡmc, slice<byte> seed, ж<rsa.PublicKey> Ꮡpub) => mysql_package.sendEncryptedPassword⁔(Ꮡmc, seed, Ꮡpub);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) auth(this ref mysqlConn mc, slice<byte> authData, @string plugin) => mysql_package.auth⁔(ref mc, authData, plugin);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error handleAuthResult(this ж<mysqlConn> Ꮡmc, slice<byte> oldAuthData, @string plugin) => mysql_package.handleAuthResult⁔(Ꮡmc, oldAuthData, plugin);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void log(this ref mysqlConn mc, params ꓸꓸꓸany vʗp) => mysql_package.log⁔(ref mc, vʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) readWithTimeout(this ref mysqlConn mc, slice<byte> b) => mysql_package.readWithTimeout⁔(ref mc, b);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (nint, error) writeWithTimeout(this ref mysqlConn mc, slice<byte> b) => mysql_package.writeWithTimeout⁔(ref mc, b);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void resetSequence(this ref mysqlConn mc) => mysql_package.resetSequence⁔(ref mc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void syncSequence(this ref mysqlConn mc) => mysql_package.syncSequence⁔(ref mc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ handleParams(this ж<mysqlConn> Ꮡmc) => mysql_package.handleParams⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error markBadConn(this ref mysqlConn mc, error err) => mysql_package.markBadConn⁔(ref mc, err);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (driver.Tx, error) Begin(this ж<mysqlConn> Ꮡmc) => mysql_package.Begin⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) begin(this ж<mysqlConn> Ꮡmc, bool readOnly) => mysql_package.begin⁔(Ꮡmc, readOnly);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Close(this ж<mysqlConn> Ꮡmc) => mysql_package.Close⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void close(this ж<mysqlConn> Ꮡmc) => mysql_package.close⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void cleanup(this ж<mysqlConn> Ꮡmc) => mysql_package.cleanup⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error error(this ж<mysqlConn> Ꮡmc) => mysql_package.error⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) Prepare(this ж<mysqlConn> Ꮡmc, @string query) => mysql_package.Prepare⁔(Ꮡmc, query);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) interpolateParams(this ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) => mysql_package.interpolateParams⁔(Ꮡmc, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) => mysql_package.Exec⁔(Ꮡmc, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error exec(this ж<mysqlConn> Ꮡmc, @string query) => mysql_package.exec⁔(Ꮡmc, query);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (driver.Rows, error) Query(this ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) => mysql_package.Query⁔(Ꮡmc, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<textRows>, error) query(this ж<mysqlConn> Ꮡmc, @string query, slice<driverꓸValue> args) => mysql_package.query⁔(Ꮡmc, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (@string, error) getSystemVar(this ж<mysqlConn> Ꮡmc, @string name) => mysql_package.getSystemVar⁔(Ꮡmc, name);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void cancel(this ж<mysqlConn> Ꮡmc, error err) => mysql_package.cancel⁔(Ꮡmc, err);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void finish(this ref mysqlConn mc) => mysql_package.finish⁔(ref mc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Ping(this ж<mysqlConn> Ꮡmc, context.Context ctx) => mysql_package.Ping⁔(Ꮡmc, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Tx, error) BeginTx(this ж<mysqlConn> Ꮡmc, context.Context ctx, driver.TxOptions opts) => mysql_package.BeginTx⁔(Ꮡmc, ctx, opts);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) QueryContext(this ж<mysqlConn> Ꮡmc, context.Context ctx, @string query, slice<driver.NamedValue> args) => mysql_package.QueryContext⁔(Ꮡmc, ctx, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ж<mysqlConn> Ꮡmc, context.Context ctx, @string query, slice<driver.NamedValue> args) => mysql_package.ExecContext⁔(Ꮡmc, ctx, query, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Stmt, error) PrepareContext(this ж<mysqlConn> Ꮡmc, context.Context ctx, @string query) => mysql_package.PrepareContext⁔(Ꮡmc, ctx, query);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error watchCancel(this ж<mysqlConn> Ꮡmc, context.Context ctx) => mysql_package.watchCancel⁔(Ꮡmc, ctx);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void startWatcher(this ж<mysqlConn> Ꮡmc) => mysql_package.startWatcher⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ CheckNamedValue(this ref mysqlConn mc, ж<driver.NamedValue> Ꮡnv) => mysql_package.CheckNamedValue⁔(ref mc, Ꮡnv);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error ResetSession(this ж<mysqlConn> Ꮡmc, context.Context ctx) => mysql_package.ResetSession⁔(Ꮡmc, ctx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool IsValid(this ж<mysqlConn> Ꮡmc) => mysql_package.IsValid⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) readNext(this ж<mysqlConn> Ꮡmc, nint n) => mysql_package.readNext⁔(Ꮡmc, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, error) readPacket(this ж<mysqlConn> Ꮡmc) => mysql_package.readPacket⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writePacket(this ж<mysqlConn> Ꮡmc, slice<byte> data) => mysql_package.writePacket⁔(Ꮡmc, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte> data, capabilityFlag capabilities, extendedCapabilityFlag extendedCapabilities, @string plugin, error err) readHandshakePacket(this ж<mysqlConn> Ꮡmc) => mysql_package.readHandshakePacket⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void initCapabilities(this ref mysqlConn mc, capabilityFlag serverCapabilities, extendedCapabilityFlag serverExtCapabilities, ж<Config> Ꮡcfg) => mysql_package.initCapabilities⁔(ref mc, serverCapabilities, serverExtCapabilities, Ꮡcfg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeHandshakeResponsePacket(this ж<mysqlConn> Ꮡmc, slice<byte> authResp, @string plugin) => mysql_package.writeHandshakeResponsePacket⁔(Ꮡmc, authResp, plugin);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeAuthSwitchPacket(this ж<mysqlConn> Ꮡmc, slice<byte> authData) => mysql_package.writeAuthSwitchPacket⁔(Ꮡmc, authData);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeCommandPacket(this ж<mysqlConn> Ꮡmc, byte command) => mysql_package.writeCommandPacket⁔(Ꮡmc, command);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeCommandPacketStr(this ж<mysqlConn> Ꮡmc, byte command, @string arg) => mysql_package.writeCommandPacketStr⁔(Ꮡmc, command, arg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeCommandPacketUint32(this ж<mysqlConn> Ꮡmc, byte command, uint32 arg) => mysql_package.writeCommandPacketUint32⁔(Ꮡmc, command, arg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<byte>, @string, error) readAuthResult(this ж<mysqlConn> Ꮡmc) => mysql_package.readAuthResult⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error handleErrorPacket(this ж<mysqlConn> Ꮡmc, slice<byte> data) => mysql_package.handleErrorPacket⁔(Ꮡmc, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<okHandler> resultUnchanged(this ж<mysqlConn> Ꮡmc) => mysql_package.resultUnchanged⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<okHandler> clearResult(this ж<mysqlConn> Ꮡmc) => mysql_package.clearResult⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (slice<mysqlField>, error) readColumns(this ж<mysqlConn> Ꮡmc, nint count, slice<mysqlField> old) => mysql_package.readColumns⁔(Ꮡmc, count, old);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error skipPackets(this ж<mysqlConn> Ꮡmc, nint n) => mysql_package.skipPackets⁔(Ꮡmc, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error skipEof(this ж<mysqlConn> Ꮡmc) => mysql_package.skipEof⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error skipColumns(this ж<mysqlConn> Ꮡmc, nint n) => mysql_package.skipColumns⁔(Ꮡmc, n);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error skipRows(this ж<mysqlConn> Ꮡmc) => mysql_package.skipRows⁔(Ꮡmc);
}
partial class mysqlᴛmysqlField {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string typeDatabaseName(this ref mysqlField mf) => mysql_package.typeDatabaseName⁔(ref mf);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Type scanType(this ref mysqlField mf) => mysql_package.scanType⁔(ref mf);
}
partial class mysqlᴛmysqlResult {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) LastInsertId(this ref mysqlResult res) => mysql_package.LastInsertId⁔(ref res);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, error) RowsAffected(this ref mysqlResult res) => mysql_package.RowsAffected⁔(ref res);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<int64> AllLastInsertIds(this ref mysqlResult res) => mysql_package.AllLastInsertIds⁔(ref res);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<int64> AllRowsAffected(this ref mysqlResult res) => mysql_package.AllRowsAffected⁔(ref res);
}
partial class mysqlᴛmysqlRows {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static slice<@string> Columns(this ref mysqlRows rows) => mysql_package.Columns⁔(ref rows);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static @string ColumnTypeDatabaseTypeName(this ref mysqlRows rows, nint i) => mysql_package.ColumnTypeDatabaseTypeName⁔(ref rows, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (bool nullable, bool ok) ColumnTypeNullable(this ref mysqlRows rows, nint i) => mysql_package.ColumnTypeNullable⁔(ref rows, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (int64, int64, bool) ColumnTypePrecisionScale(this ref mysqlRows rows, nint i) => mysql_package.ColumnTypePrecisionScale⁔(ref rows, i);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static reflect.Type ColumnTypeScanType(this ref mysqlRows rows, nint i) => mysql_package.ColumnTypeScanType⁔(ref rows, i);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static error /*err*/ Close(this ref mysqlRows rows) => mysql_package.Close⁔(ref rows);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static bool /*b*/ HasNextResultSet(this ref mysqlRows rows) => mysql_package.HasNextResultSet⁔(ref rows);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) nextResultSet(this ref mysqlRows rows) => mysql_package.nextResultSet⁔(ref rows);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, error) nextNotEmptyResultSet(this ref mysqlRows rows) => mysql_package.nextNotEmptyResultSet⁔(ref rows);
}
partial class mysqlᴛmysqlStmt {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Rows, error) QueryContext(this ref mysqlStmt stmt, context.Context ctx, slice<driver.NamedValue> args) => mysql_package.QueryContext⁔(ref stmt, ctx, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) ExecContext(this ж<mysqlStmt> Ꮡstmt, context.Context ctx, slice<driver.NamedValue> args) => mysql_package.ExecContext⁔(Ꮡstmt, ctx, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (uint16, error) readPrepareResultPacket(this ref mysqlStmt stmt) => mysql_package.readPrepareResultPacket⁔(ref stmt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeCommandLongData(this ref mysqlStmt stmt, nint paramID, slice<byte> arg) => mysql_package.writeCommandLongData⁔(ref stmt, paramID, arg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error writeExecutePacket(this ref mysqlStmt stmt, slice<driverꓸValue> args) => mysql_package.writeExecutePacket⁔(ref stmt, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Close(this ref mysqlStmt stmt) => mysql_package.Close⁔(ref stmt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static nint NumInput(this ref mysqlStmt stmt) => mysql_package.NumInput⁔(ref stmt);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static driver.ValueConverter ColumnConverter(this ref mysqlStmt stmt, nint idx) => mysql_package.ColumnConverter⁔(ref stmt, idx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ CheckNamedValue(this ref mysqlStmt stmt, ж<driver.NamedValue> Ꮡnv) => mysql_package.CheckNamedValue⁔(ref stmt, Ꮡnv);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (driver.Result, error) Exec(this ref mysqlStmt stmt, slice<driverꓸValue> args) => mysql_package.Exec⁔(ref stmt, args);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (driver.Rows, error) Query(this ref mysqlStmt stmt, slice<driverꓸValue> args) => mysql_package.Query⁔(ref stmt, args);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (ж<binaryRows>, error) query(this ref mysqlStmt stmt, slice<driverꓸValue> args) => mysql_package.query⁔(ref stmt, args);
}
partial class mysqlᴛmysqlTx {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Commit(this ref mysqlTx tx) => mysql_package.Commit⁔(ref tx);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ Rollback(this ref mysqlTx tx) => mysql_package.Rollback⁔(ref tx);
}
partial class mysqlᴛnoCopy {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Lock(this ref noCopy _) => mysql_package.Lock⁔(ref _);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static void Unlock(this ref noCopy _) => mysql_package.Unlock⁔(ref _);
}
partial class mysqlᴛokHandler {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ handleInFileRequest(this ж<okHandler> Ꮡmc, @string name) => mysql_package.handleInFileRequest⁔(Ꮡmc, name);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readResultOK(this ж<okHandler> Ꮡmc) => mysql_package.readResultOK⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static (nint, bool, error) readResultSetHeaderPacket(this ж<okHandler> Ꮡmc) => mysql_package.readResultSetHeaderPacket⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static ж<mysqlConn> conn(this ж<okHandler> Ꮡmc) => mysql_package.conn⁔(Ꮡmc);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error handleOkPacket(this ref okHandler mc, slice<byte> data) => mysql_package.handleOkPacket⁔(ref mc, data);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error discardResults(this ж<okHandler> Ꮡmc) => mysql_package.discardResults⁔(Ꮡmc);
}
partial class mysqlᴛtextRows {
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error readRow(this ref textRows rows, slice<driverꓸValue> dest) => mysql_package.readRow⁔(ref rows, dest);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error /*err*/ NextResultSet(this ref textRows rows) => mysql_package.NextResultSet⁔(ref rows);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] internal static error Next(this ref textRows rows, slice<driverꓸValue> dest) => mysql_package.Next⁔(ref rows, dest);
}
// </MethodForwarders>
