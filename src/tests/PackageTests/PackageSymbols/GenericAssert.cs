using go;

namespace go;

// A type assertion to an INSTANTIATED generic interface, written the way go2cs converts it (P2, 2026-11-30, COORD
// ruling for train 22). In Go:
//     type Source[T any] interface { Next() T; Name() string }
//     type direct struct{}                         // Next() int, Name() string
//     type nextOnly struct{}                       // Next() int only
//     _, ok := any(direct{}).(Source[int])         // true
//     _, ok = any(nextOnly{}).(Source[int])        // false: no Name
//     _ = any(nextOnly{}).(Source[int])            // panics: interface conversion
// No conversion records either pair, so the runtime answers from the method set. go2cs-gen, from the go.gen package
// this consumer references as a converted application does, emits the interface's shells generic over T, and the
// interface carries a static field that builds its object shell, so Native AOT has code for Source<nint>'s shell from
// this program's own assertion. Before the cure the first read false. Without go.gen no shells exist at all, and it
// reads false under the cure too (aot-smoke 46397764043).
[GoPackage("genericassert")]
public static partial class genericassert_package
{
    [GoType] public partial interface Source<T>
    {
        T Next();
        @string Name();
    }

    internal partial struct direct;

    internal partial struct nextOnly;

    internal static nint Next(this direct _) => 1;

    internal static @string Name(this direct _) => "direct";

    internal static nint Next(this nextOnly _) => 3;

    // Judged: true, false, panics.
    public static string Read()
    {
        (Source<nint> s, bool hit) = ((object)new direct())._<Source<nint>>(builtin.ᐧ);
        (Source<nint> _, bool miss) = ((object)new nextOnly())._<Source<nint>>(builtin.ᐧ);

        string one;

        try
        {
            ((object)new nextOnly())._<Source<nint>>();
            one = "no panic";
        }
        catch (PanicException)
        {
            one = "panics";
        }

        return $"direct is Source[int]: {(hit ? "true" : "false")} ({(hit ? $"{s.Next()} {s.Name()}" : "-")}); " +
            $"nextOnly is Source[int]: {(miss ? "true" : "false")}; nextOnly.(Source[int]): {one}";
    }
}
