# Parts for the pages of mysql-cs

There is no kit of github.com/go-sql-driver/mysql yet, so this has the parts that do not need one. They were run on
linux/amd64 on 2026-12-27 with v1.10.0, converted with go2cs 1.26.12.1 by the recipe below.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.database;
using go.github.com.go_sql_driver;
using static go.builtin;
using mysql = go.github.com.go_sql_driver.mysql_package;
using sql = go.database.sql_package;

var (config, err) = mysql.ParseDSN("ann:secret@tcp(127.0.0.1:3306)/books?parseTime=true");
if (err != null) throw new Exception(err.Error());
Console.WriteLine($"{config.Value.User} at {config.Value.Addr}, database {config.Value.DBName}");

(var connector, err) = mysql.NewConnector(config);
var db = sql.OpenDB(connector);

var version = Ꮡ<@string>("");
err = db.QueryRow("select version()").Scan(version);
Console.WriteLine(err == null ? version.Value : err.Error());
```

It needs a MySQL server at the address in `mysql.ParseDSN`, and prints the server's version last. Without a server it
prints:

```text
ann at 127.0.0.1:3306, database books
dial tcp 127.0.0.1:3306: connect: connection refused
```

## Differences and limits

- The driver registers itself when the program first uses the package. A program that only names it, in
  `sql.Open("mysql", ...)`, gets the error `unknown driver "mysql" (forgotten import?)`. The line
  `_ = new mysql.MySQLDriver();` before it does what `import _ "github.com/go-sql-driver/mysql"` does in Go. The example
  needs no such line, because it uses the package itself.

## Convert it yourself

```
dotnet tool install -g go2cs --version 1.26.12.1
git clone --branch v1.10.0 https://github.com/go-sql-driver/mysql
cd mysql
go2cs -recurse=nuget . ../mysql-converted
```
