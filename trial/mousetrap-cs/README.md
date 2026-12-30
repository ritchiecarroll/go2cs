# mousetrap-cs

A copy for the trial, with the example of the page alone.

## Example

A C# program that calls the package. In a new console project, replace `Program.cs` with it.

```csharp
using mousetrap = go.github.com.inconshreveable.mousetrap_package;

if (mousetrap.StartedByExplorer())
{
    Console.WriteLine("This is a command-line program. Start it from a terminal.");
    Console.ReadKey();
    return;
}
Console.WriteLine("Started from a terminal.");
```

It prints:

```text
Started from a terminal.
```

[How each part of Go looks in C#](https://go2cs.net/ConsumingGoFromCSharp.html): strings, slices, maps, errors,
pointers, goroutines and channels.

