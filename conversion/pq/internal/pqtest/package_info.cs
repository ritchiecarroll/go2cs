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
using proto = go.github.com.lib.pq.@internal.proto_package;
using sql = go.database.sql_package;
using testing = go.testing_package;
// </ImportedTypeAliases>

using go;
using static go.github.com.lib.pq.@internal.pqtest_package;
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
[assembly: GoDynamicTypeLift("696e746572666163657b4578656328737472696e672c202e2e2e616e7929202864617461626173652f73716c2e526573756c742c206572726f72297d", "Exec_db")]
[assembly: GoDynamicTypeLift("696e746572666163657b5072657061726528737472696e672920282a64617461626173652f73716c2e53746d742c206572726f72297d", "Prepare_db")]
[assembly: GoDynamicTypeLift("696e746572666163657b517565727928737472696e672c202e2e2e616e792920282a64617461626173652f73716c2e526f77732c206572726f72297d", "Query_db")]
// </ExportedTypeAliases>

// As types are cast to interfaces in Go source code, the go2cs code converter
// will generate an assembly level `GoImplement` attribute for each unique cast.
// This allows the interface to be implemented in the C# source code using source
// code generation (see go2cs-gen). Resolving each duck-typed cast at compile time
// this way is what keeps startup free of reflection.

// <InterfaceImplementations>
// </InterfaceImplementations>

// <ImplicitConversions>
// </ImplicitConversions>

// This is a Go internal or vendored package: Go lets only code at or below the root named
// below import it. It stays public to .NET, so go2cs-gen and go.lib's analyzer warn
// (GO2CS0022) on hand-written C# that names its types from outside that root.
[assembly: GoInternalRoot("github.com/lib/pq")]

// Go source positions are recorded here, one `GoPositionMap` attribute per converted
// source file in this compilation, so that `runtime.Caller` and the tracebacks built on it
// can name the GO file and line a frame was converted from rather than the emitted C# one.
// Each record carries the Go file's identity and an encoded C#-line to Go-line table
// TOGETHER: a frame either has a record and reports a position that exists in the Go tree,
// or has none - golib, the BCL and hand-written conversions - and reports its own C# position.

// <GoSourcePositionMaps>
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/internal/pqtest/fake.go", "fake.cs", "ABpCgoKCpoKCqIKCgpSogoKClKiCgoKUpoKogpKCgoKClJTOgoKYgoKUqIKUgoSmmIKUqIKCuoKmhIKClIKChoKUgqaYgoKmgoKCgpSogoKCAAUW0oKUmIKCgpSmgoKCnJS0tMSCpoKCgoKCgpSUgoKCgpSCgsa0pIKUlKqCgoKCqKKCgoKCgpQ=", "77-88:1")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/internal/pqtest/pqtest.go", "pqtest.cs", "ABUggoKCgoKCpoKCgqaCgoK4goKClKSkpNqCtKQAAhCAgKqi2oKCgoKmgoKCgoKmhpSqgoKCgpTKmqKCgoKUkoKCgpSCgoKqooKCgpSogoKCgpSCgpCS7KKCgoKUqIKCgoL6poKCgqaCgoKCgqaCgpCk6KaCgoIABxCmgoKCpoKSgoKUgoKmmIKUgoKmgqKCgpSUpoKClIKUrKaCgsiktA==", "79-91:1;80-84:1.1;125-133:1;157-157:1;202-202:1;232-264:1", "", "104=HasPrefix/1/2/1,HasPrefix/2/2/2")]
[assembly: GoPositionMap("github.com/lib/pq@v1.12.3/internal/pqtest/ztest.go", "ztest.cs", "AA82goKUgpSCgoKUlIKCgqaUqKKCgoKClKiigoKCuqKCgoK6goKClIKCpoKCgoIAAyyCgoKClKaCgqY=")]
// </GoSourcePositionMaps>

namespace go.github.com.lib.pq.@internal;

using static go.github.com.lib.pq.@internal.pqtest_package;
using net = go.net_package;
using proto = go.github.com.lib.pq.@internal.proto_package;
using sql = go.database.sql_package;
using testing = go.testing_package;
using ꓸꓸꓸany = variadic<any>;

[global::System.ComponentModel.EditorBrowsable(global::System.ComponentModel.EditorBrowsableState.Never)]
[GoPackage("pqtest", ImportPath = "github.com/lib/pq/internal/pqtest")]
public static partial class pqtest_package
{
    // C# nested types declared with no access modifier are always private, and the
    // Go type declarations in this package's converted sources are deliberately
    // bare so they read more like the original Go code. The real accessibility for
    // the types - public for a Go-exported name, internal otherwise - are defined
    // via declarations below.

    // <TypeAccessibility>
    public partial interface Exec_db {}
    public partial interface Prepare_db {}
    public partial interface Query_db {}
    public partial struct Fake {}
    [GoValueClone("V")] public partial struct Null<T> {}
    public partial struct Stmt {}
    // </TypeAccessibility>

    // Go initializes an imported package before the importing package, for every import
    // form - not only the blank one. .NET would never load an assembly nothing has touched
    // yet, so each import that initializes anything is forced below: once per assembly, and
    // ahead of this package's own `init` functions, which this file being the first compile
    // item of the project guarantees.

    // <ImportInitializers>
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸtls() => builtin.initPackage(typeof(crypto.tls_package));
    [GoInit] internal static void initᴛᴛimportꓸcryptoꓸx509() => builtin.initPackage(typeof(crypto.x509_package));
    [GoInit] internal static void initᴛᴛimportꓸdatabaseꓸsql() => builtin.initPackage(typeof(database.sql_package));
    [GoInit] internal static void initᴛᴛimportꓸencodingꓸbinary() => builtin.initPackage(typeof(encoding.binary_package));
    [GoInit] internal static void initᴛᴛimportꓸerrors() => builtin.initPackage(typeof(errors_package));
    [GoInit] internal static void initᴛᴛimportꓸfmt() => builtin.initPackage(typeof(fmt_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸpqutil() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.pqutil_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸinternalꓸproto() => builtin.initPackage(typeof(go.github.com.lib.pq.@internal.proto_package));
    [GoInit] internal static void initᴛᴛimportꓸgithub_comꓸlibꓸpqꓸoid() => builtin.initPackage(typeof(go.github.com.lib.pq.oid_package));
    [GoInit] internal static void initᴛᴛimportꓸio() => builtin.initPackage(typeof(io_package));
    [GoInit] internal static void initᴛᴛimportꓸioꓸfs() => builtin.initPackage(typeof(go.io.fs_package));
    [GoInit] internal static void initᴛᴛimportꓸmath() => builtin.initPackage(typeof(math_package));
    [GoInit] internal static void initᴛᴛimportꓸnet() => builtin.initPackage(typeof(net_package));
    [GoInit] internal static void initᴛᴛimportꓸos() => builtin.initPackage(typeof(os_package));
    [GoInit] internal static void initᴛᴛimportꓸpathꓸfilepath() => builtin.initPackage(typeof(path.filepath_package));
    [GoInit] internal static void initᴛᴛimportꓸregexp() => builtin.initPackage(typeof(regexp_package));
    [GoInit] internal static void initᴛᴛimportꓸstrconv() => builtin.initPackage(typeof(strconv_package));
    [GoInit] internal static void initᴛᴛimportꓸstrings() => builtin.initPackage(typeof(strings_package));
    [GoInit] internal static void initᴛᴛimportꓸsync() => builtin.initPackage(typeof(sync_package));
    [GoInit] internal static void initᴛᴛimportꓸtesting() => builtin.initPackage(typeof(testing_package));
    // </ImportInitializers>
}

// A Go method is an extension method on its receiver type. The methods of one type are
// in a class of their own beside the package class, so that a method and a package-level
// type, constant or variable can share a name as they do in Go. Each class is declared
// below with the type it holds the methods of; its blocks are in the converted sources,
// in Go's declaration order.

// <MethodHolders>
[GoMethodHost(typeof(pqtest_package.Fake)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqtestᴛFake;
[GoMethodHost(typeof(pqtest_package.Stmt)), EditorBrowsable(EditorBrowsableState.Never)] public static partial class pqtestᴛStmt;
// </MethodHolders>

// A Go method's body sits in its package class beside its type, named with a trailing U+2054 (`String⁔`),
// which no Go identifier can spell. The Go-named extension method its holder declares is a one-line
// forwarder to that body: every call, interface and method set reads the forwarder, and the runtime names
// the body's frame as the Go method.
// <MethodForwarders>
partial class pqtestᴛFake {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string DSN(this Fake f) => pqtest_package.DSN⁔(f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Host(this Fake f) => pqtest_package.Host⁔(f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static @string Port(this Fake f) => pqtest_package.Port⁔(f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void Close(this Fake f) => pqtest_package.Close⁔(f);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static void accept(this Fake f, Action<Fake, net.Conn> fun) => pqtest_package.accept⁔(f, fun);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void Startup(this Fake f, net.Conn cn, map<@string, @string> @params) => pqtest_package.Startup⁔(f, cn, @params);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static (float32, map<@string, @string>, bool) ReadStartup(this Fake f, net.Conn cn) => pqtest_package.ReadStartup⁔(f, cn);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WriteStartup(this Fake f, net.Conn cn, map<@string, @string> @params) => pqtest_package.WriteStartup⁔(f, cn, @params);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static (proto.RequestCode, slice<byte>, bool) ReadMsg(this Fake f, net.Conn cn) => pqtest_package.ReadMsg⁔(f, cn);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] internal static (proto.RequestCode, slice<byte>, bool) read(this Fake f, net.Conn cn, bool startup) => pqtest_package.read⁔(f, cn, startup);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void WriteMsg(this Fake f, net.Conn cn, proto.ResponseCode code, @string msg) => pqtest_package.WriteMsg⁔(f, cn, code, msg);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void SimpleQuery(this Fake f, net.Conn cn, @string tag, params ꓸꓸꓸany valuesʗp) => pqtest_package.SimpleQuery⁔(f, cn, tag, valuesʗp);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WriteBackendKeyData(this Fake f, net.Conn cn, nint pid, slice<byte> secretKey) => pqtest_package.WriteBackendKeyData⁔(f, cn, pid, secretKey);
    [MethodImpl(MethodImplOptions.AggressiveInlining), StackTraceHidden, DebuggerStepThrough] public static void WriteNegotiateProtocolVersion(this Fake f, net.Conn cn, nint newestMinor, slice<@string> options) => pqtest_package.WriteNegotiateProtocolVersion⁔(f, cn, newestMinor, options);
}
partial class pqtestᴛStmt {
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static sql.Result MustExec(this ref Stmt s, testing.TB t, params ꓸꓸꓸany argsʗp) => pqtest_package.MustExec⁔(ref s, t, argsʗp);
    [MethodImpl(MethodImplOptions.NoInlining), StackTraceHidden, DebuggerStepThrough, global::System.Security.DynamicSecurityMethod] public static void MustClose(this ref Stmt s, testing.TB t) => pqtest_package.MustClose⁔(ref s, t);
}
// </MethodForwarders>
