# cobra-cs

A copy for the trial, with the example of the page alone.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using go;
using go.github.com.spf13;
using static go.builtin;
using cobra = go.github.com.spf13.cobra_package;

var root = Ꮡ(new cobra.Command(Use: "greet NAME", Short: "Say hello to someone", Args: cobra.ExactArgs(1)));
var times = root.Value.Flags().IntP("times", "t", 1, "how often");
root.Value.Run = (_, names) => { for (nint i = 0; i < times.Value; i++) Console.WriteLine($"Hello, {names[0]}!"); };

root.Value.SetArgs(new @string[] { "Ann", "--times", "2" }.slice());
if (root.Execute() != null) Environment.Exit(1);
```

It prints:

```text
Hello, Ann!
Hello, Ann!
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

