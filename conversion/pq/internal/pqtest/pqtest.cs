namespace go.github.com.lib.pq.@internal;

using tls = crypto.tls_package;
using x509 = crypto.x509_package;
using sql = database.sql_package;
using fmt = fmt_package;
using os = os_package;
using strings = strings_package;
using sync = sync_package;
using testing = testing_package;
using pqutil = go.github.com.lib.pq.@internal.pqutil_package;
using crypto;
using database;
using fs = go.io.fs_package;
using go.github.com.lib.pq.@internal;
using ꓸꓸꓸany = variadic<any>;
using ꓸꓸꓸstring = variadic<@string>;
using ꓸꓸꓸжsqlꓸDB = variadic<ж<database.sql_package.DB>>;

partial class pqtest_package {

public static bool Pgbouncer() { return os.Getenv("PGPORT") == "6432"u8; }
public static bool Pgpool() { return os.Getenv("PGPORT") == "7432"u8; }
public static bool Cockroach() { return os.Getenv("PGPORT") == "26257"u8; }
public static partial void SkipPgbouncer(testing.TB t) {
    t.Helper();
    if (Pgbouncer()) {
        t.Skip("skipped for pgbouncer (PGPORT=6432)");
    }
}
public static partial void SkipPgpool(testing.TB t) {
    t.Helper();
    if (Pgpool()) {
        t.Skip("skipped for pgpool (PGPORT=7432)");
    }
}
public static partial void SkipCockroach(testing.TB t) {
    t.Helper();
    if (Cockroach()) {
        t.Skip("skipped for cockroach (PGPORT=26257)");
    }
}

public static bool ForceBinaryParameters() {
    var (v, ok) = os.LookupEnv("PQTEST_BINARY_PARAMETERS");
    if (!ok) {
        return false;
    }
    var exprᴛ1 = strings.ToLower(v);
    switch (ᐧ) {
    case {} when exprᴛ1 == "1"u8 || exprᴛ1 == "yes"u8 || exprᴛ1 == "true"u8: {
        return true;
    }
    case {} when exprᴛ1 == "0"u8 || exprᴛ1 == "no"u8 || exprᴛ1 == "false"u8: {
        return false;
    }
    default: {
        throw panic("unexpected value for PQTEST_BINARY_PARAMETERS");
        break;
    }}

}

public static bool InvalidCertificate(error err) {
    switch (err.type()) {
    case x509.UnknownAuthorityError _:
    case x509.HostnameError _:
    case ж<tls.CertificateVerificationError> _: {
        return true;
    }}

    return false;
}

public static void Unsetenv(ж<testing.T> t, @string k) {
    t.Setenv(k, "");
    os.Unsetenv(k);
}

public static ж<T> Ptr<T>(T tʗp) {
    ref var t = ref heap(tʗp.ΔCopy(), out var Ꮡt);

    return Ꮡt;
}

internal static readonly ж<sync.Once> ᏑenvOnce = new StaticBox<sync.Once>(default(sync.Once));
internal static ref sync.Once envOnce => ref ((StaticBox<sync.Once>)ᏑenvOnce).ValueSlot;

public static @string DSN(@string conninfo) {
    ᏑenvOnce.Do([GoFunc("DSN.func1")] () => {
        [GoFunc("DSN.func1.1")] void defaultTo(@string k, @string v) {
            var (_, ok) = os.LookupEnv(k); if (!ok) {
                os.Setenv(k, v);
            }
        }
        defaultTo("PGHOST", "localhost");
        defaultTo("PGDATABASE", "pqgo");
        defaultTo("PGUSER", "pqgo");
        defaultTo("PGSSLMODE", "disable");
        defaultTo("PGCONNECT_TIMEOUT", "20");
        os.Setenv("PGAPPNAME", "pqgo");
    });

    if (ForceBinaryParameters() && !strings.HasPrefix(conninfo, "postgres://") && !strings.HasPrefix(conninfo, "postgresql://")) {
        conninfo += " binary_parameters=yes"u8;
    }
    return conninfo;
}

public static @string Home(ж<testing.T> t) {
    t.Helper();
    t.Setenv("HOME", t.TempDir());
    var err = os.MkdirAll(pqutil.Home(true), 511); if (err != nil) {
        t.Fatal(err);
    }
    return pqutil.Home(true);
}

internal static readonly ж<sync.Mutex> Ꮡmu = new StaticBox<sync.Mutex>(default(sync.Mutex));
internal static ref sync.Mutex mu => ref ((StaticBox<sync.Mutex>)Ꮡmu).ValueSlot;
internal static map<ж<sql.DB>, slice<Action>> cleanups = new map<ж<sql.DB>, slice<Action>>();

public static (ж<sql.DB>, error) DB(testing.TB t, params ꓸꓸꓸstring conninfoʗp) {
    var conninfo = conninfoʗp.slice();

    t.Helper();
    var (db, err) = sql.Open("postgres", DSN(strings.Join(conninfo, " ")));
    if (err != nil) {
        t.Fatalf("pqtest.DB: %s", err);
    }
    var dbʗ1 = db;
    t.Cleanup([GoFunc("DB.func1")] () => { GoFrame ᒐ = default; try {
        Ꮡmu.Lock();
        defer(Ꮡmu.Unlock, ref ᒐ);
        for (nint i = len(cleanups[dbʗ1]) - 1; i >= 0; i--) {
            cleanups[dbʗ1][i]();
        }
        delete(cleanups, dbʗ1);
        dbʗ1.Close();
    } catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); } finally { ᒐ.Run(); } });
    return (db, db.Ping());
}

public static partial ж<sql.DB> MustDB(testing.TB t, params ꓸꓸꓸstring conninfoʗp) {
    var conninfo = conninfoʗp;

    t.Helper();
    var (db, err) = DB(t, conninfo.ꓸꓸꓸ);
    if (err != nil) {
        t.Fatalf("pqtest.MustDB: %s", err);
    }
    return db;
}

public static ж<sql.Tx> Begin(testing.TB t, ж<sql.DB> db) { GoFrame ᒐ = default; try {
    t.Helper();
    var (tx, err) = db.Begin();
    if (err != nil) {
        t.Fatalf("pqtest.Begin: %s", err);
    }
    Ꮡmu.Lock();
    defer(Ꮡmu.Unlock, ref ᒐ);
    var txʗ1 = tx;
    cleanups[db] = append(cleanups[db], [GoFunc("Begin.func1")] () => {
        txʗ1.Rollback();
    });
    return tx;
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

partial struct Stmt {
    /*embed*/ public ж<database.sql_package.Stmt> ΔStmt;
}

internal static partial sql.Result MustExec⁔(/*this*/ ref Stmt s, testing.TB t, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    t.Helper();
    var (res, err) = s.ΔStmt.Exec(args.ꓸꓸꓸ);
    if (err != nil) {
        t.Fatalf("pqtest.Stmt.MustExec: %s", err);
    }
    return res;
}

internal static partial void MustClose⁔(/*this*/ ref Stmt s, testing.TB t) {
    t.Helper();
    var err = s.ΔStmt.Close();
    if (err != nil) {
        t.Fatalf("pqtest.Stmt.MustClose: %s", err);
    }
}

public partial interface Prepare_db /*dyn*/ {
    (ж<sql.Stmt>, error) Prepare(@string _);
}

public static ж<Stmt> Prepare(testing.TB t, Prepare_db db, @string q, params ꓸꓸꓸжsqlꓸDB sqldbʗp) { GoFrame ᒐ = default; try {
    var sqldb = sqldbʗp.slice();

    t.Helper();
    var (stmt, err) = db.Prepare(q);
    if (err != nil) {
        t.Fatalf("pqtest.Prepare: %s", err);
    }

    if (len(sqldb) == 0) {
        sqldb = new slice<ж<sql.DB>>(1);
        bool ok = default;
        (sqldb[0], ok) = db._<ж<sql.DB>>(ᐧ);
        if (!ok) {
            t.Fatalf("pqtest.Prepare: must pass sql.DB when using transaction");
        }
    }
    Ꮡmu.Lock();
    defer(Ꮡmu.Unlock, ref ᒐ);
    var stmtʗ1 = stmt;
    cleanups[sqldb[0]] = append(cleanups[sqldb[0]], [GoFunc("Prepare.func1")] () => {
        stmtʗ1.Close();
    });

    return Ꮡ(new Stmt(stmt));
} catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); return default; } finally { ᒐ.Run(); } }

public partial interface Exec_db /*dyn*/ {
    (sql.Result, error) Exec(@string _Δp0, params ꓸꓸꓸany ʗp);
}

public static partial void Exec(testing.TB t, Exec_db db, @string q, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    t.Helper();
    var (_, err) = db.Exec(q, args.ꓸꓸꓸ);
    if (err != nil) {
        t.Fatalf("pqtest.Exec: %s", err);
    }
}

public partial interface Query_db /*dyn*/ {
    (ж<sql.Rows>, error) Query(@string _Δp0, params ꓸꓸꓸany ʗp);
}

public static slice<map<@string, T>> Query<T>(testing.TB t, Query_db db, @string q, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    t.Helper();
    var (rows, err) = db.Query(q, args.ꓸꓸꓸ);
    if (err != nil) {
        t.Fatalf("pqtest.Query: %s", err);
    }

    ref var res = ref heap<slice<map<@string, T>>>(new slice<map<@string, T>>(0, 16), out var Ꮡres);
    var rowsʗ1 = rows;
    [GoFunc("Query[...].func1")] void readRows(nint rs) {
        var (cols, errΔ1) = rowsʗ1.Columns();
        if (errΔ1 != nil) {
            t.Fatalf("pqtest.Query: %s", errΔ1);
        }
        while (rowsʗ1.Next()) {
            if (rowsʗ1.Err() != nil) {
                t.Fatalf("pqtest.Query: %s", rowsʗ1.Err());
            }

            slice<T> vals = new slice<T>(len(cols));
            slice<any> ptrs = new slice<any>(len(cols));
            foreach (var i in range(len(vals))) {
                ptrs[i] = Ꮡ(vals, i);
            }
            var errΔ2 = rowsʗ1.Scan(ptrs.ꓸꓸꓸ);
            if (errΔ2 != nil) {
                t.Fatalf("pqtest.Query: %s", errΔ2);
            }

            var r = new map<@string, T>{};
            foreach (var (i, vᴛ1) in range(vals)) {
                var v = vᴛ1.ΔCopy();

                @string k = cols[i];
                if (rs > 0) {
                    k = fmt.Sprintf("(rs %d) %s"u8, rs, k);
                }
                r[k] = v.ΔCopy();
            }
            Ꮡres.ValueSlot = append(Ꮡres.ValueSlot, r);
        }
    }
    readRows(0);
    for (nint i = 1; rows.NextResultSet(); i++) {
        readRows(i);
    }
    var errΔ3 = rows.Close(); if (errΔ3 != nil) {
        t.Fatalf("pqtest.Query: %s", errΔ3);
    }
    return res;
}

public static map<@string, T> QueryRow<T>(testing.TB t, Query_db db, @string q, params ꓸꓸꓸany argsʗp) {
    var args = argsʗp;

    t.Helper();
    var rows = Query<T>(t, db, q, args.ꓸꓸꓸ);
    switch (len(rows)) {
    case 0: {
        break;
    }
    case 1: {
        return rows[0];
    }
    default: {
        t.Fatalf("pqtest.QueryRow: query returned %d rows", len(rows));
        break;
    }}

    return default;
}

partial struct Null<T> {
    public T V;
    public bool Valid;
}

} // end pqtest_package
