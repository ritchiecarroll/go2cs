namespace go.SealedRivalSignature;

using fmt = fmt_package;

partial class lib_package {

partial struct Note {
    public @string Text;
}

partial interface Doer {
    @string @do(nint n);
}

partial interface Noter {
    @string @do(Note note, nint n);
}

partial interface Pair {
    @string @do(nint n);
    @string undo();
}

partial struct Base /*num:nint*/;

internal static @string do⁔(/*this*/ Base b, nint n) { return fmt.Sprint("lib do ", (nint)b + n); }
internal static @string undo⁔(/*this*/ Base b) { return fmt.Sprint("lib undo ", (nint)b); }

partial struct Noted {
    public @string Name;
}

internal static @string do⁔(/*this*/ ref Noted o, Note note, nint n) { return fmt.Sprint("lib note ", o.Name, note.Text, n); }

public static partial @string Call(Doer d) { return d.@do(1); }

public static partial @string CallNoter(Noter o) { return o.@do(new Note("!"), 2); }

} // end lib_package
