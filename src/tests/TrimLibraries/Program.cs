using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Xml.Serialization;
using Dapper;
using go;
using Microsoft.Data.Sqlite;
using Microsoft.Extensions.DependencyInjection;
using Newtonsoft.Json;
using image = go.image_package;
using strings = go.strings_package;
using token = go.go.token_package;
using url = go.net.url_package;

// One line per use, as an ordinary program would write it. A trimmed publish has to print what the untrimmed build prints.
static void Try(string name, Func<object> use)
{
    try { Console.WriteLine($"{name}: {use()}"); }
    catch (Exception e)
    {
        while (e.InnerException is not null) e = e.InnerException;
        Console.WriteLine($"{name}: FAILED {e.GetType().Name}: {e.Message.Split('\n')[0].Trim()}");
    }
}

// Read from a file, so no compiler can see which type is meant.
static string Name(int line) => File.ReadAllLines(Path.Combine(AppContext.BaseDirectory, "names.txt"))[line];

Try("Go call", () => strings.ToUpper("converted go"u8));

// The program's own classes.
Try("Newtonsoft.Json write", () => JsonConvert.SerializeObject(new Order { Id = 7, Customer = new() { Name = "Ann" } }));
Try("Newtonsoft.Json read", () => JsonConvert.DeserializeObject<Invoice>("{\"Number\":12,\"Lines\":[{\"Text\":\"a\",\"Price\":2.5}]}").Show());
Try("YamlDotNet read", () => new YamlDotNet.Serialization.DeserializerBuilder().Build().Deserialize<Settings>("Host: local\nPort: 80\n").Show());
Try("XmlSerializer write", () => { StringWriter w = new(); new XmlSerializer(typeof(Settings)).Serialize(w, new Settings { Host = "h", Port = 1 }); return w.ToString().Contains("<Port>1</Port>"); });
Try("Sqlite", () => { using SqliteConnection c = new("Data Source=:memory:"); c.Open(); using SqliteCommand k = c.CreateCommand(); k.CommandText = "select 6*7"; return k.ExecuteScalar(); });
Try("Dapper", () => { using SqliteConnection c = new("Data Source=:memory:"); c.Open(); return c.QuerySingle<Row>("select 5 as Id, 'five' as Label").Show(); });
Try("Container", () => { ServiceCollection s = new(); s.AddSingleton<IClock, Clock>(); s.AddTransient<Greeter>(); return s.BuildServiceProvider().GetRequiredService<Greeter>().Hello(); });
Try("Class by name", () => ((IPlugin)Activator.CreateInstance(Type.GetType(Name(0))!)!).Run("x"));

// Types of go.* packages, reached by the same libraries. The program itself reads none of their fields.
Try("Newtonsoft.Json write, Go struct", () => JsonConvert.SerializeObject(new image.Point { X = 3, Y = 4 }));
Try("Newtonsoft.Json read, Go struct", () => JsonConvert.DeserializeObject<image.Point>("{\"X\":3,\"Y\":4}"));
Try("Newtonsoft.Json write, Go struct in a class", () => JsonConvert.SerializeObject(new Mark { Name = "m", At = new token.Position { Line = 3, Column = 4 } }));
Try("Newtonsoft.Json read, Go struct in a class", () => { Mark m = JsonConvert.DeserializeObject<Mark>("{\"Name\":\"m\",\"At\":{\"Line\":3,\"Column\":4}}"); return $"{m.Name} {m.At}"; });
Try("Fields of a Go struct", () => string.Join(" ", typeof(url.URL).GetFields().Select(f => f.Name)));
Try("Container, Go struct", () => { ServiceCollection s = new(); s.AddTransient(typeof(image.Rectangle)); return s.BuildServiceProvider().GetRequiredService(typeof(image.Rectangle)); });
Try("Container, Go struct as a dependency", () => { ServiceCollection s = new(); s.AddSingleton(typeof(image.Point), new image.Point { X = 5, Y = 6 }); s.AddTransient<Cursor>(); return s.BuildServiceProvider().GetRequiredService<Cursor>().Show(); });
Try("Go struct by name", () => Activator.CreateInstance(Type.GetType(Name(1))!));

// An object mapper looks for a conversion operator by its name.
Try("Go string's conversion, by its name", () => Type.GetType(Name(2))!.GetMethod("op_Implicit", [typeof(string)])!.Invoke(null, ["text"]));

public class Customer { public string Name { get; set; } }
public class Order { public int Id { get; set; } public Customer Customer { get; set; } }
public class Line { public string Text { get; set; } public decimal Price { get; set; } }
public class Invoice { public int Number { get; set; } public List<Line> Lines { get; set; } public string Show() => $"{Number} {Lines.Count} {Lines[0].Text} {Lines[0].Price}"; }
public class Settings { public string Host { get; set; } public int Port { get; set; } public string Show() => $"{Host}:{Port}"; }
public class Row { public long Id { get; set; } public string Label { get; set; } public string Show() => $"{Id} {Label}"; }
public class Mark { public string Name { get; set; } public token.Position At { get; set; } }
public class Cursor(image.Point at) { public string Show() => $"at {at}"; }
public interface IClock { int Now(); }
public class Clock : IClock { public int Now() => 9; }
public class Greeter(IClock clock) { public string Hello() => $"hello at {clock.Now()}"; }
public interface IPlugin { string Run(string s); }

namespace Plugins
{
    public class Upper : IPlugin { public string Run(string s) => s.ToUpperInvariant() + "!"; }
}
