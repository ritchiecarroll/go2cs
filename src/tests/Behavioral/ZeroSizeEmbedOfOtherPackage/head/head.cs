namespace go.ZeroSizeEmbedOfOtherPackage;

using System.Runtime.InteropServices;

partial class head_package {

partial struct noCopy {
}
partial struct other {
}
partial struct both {
    /*embed*/ internal noCopy noCopy;
    internal other a;
    internal other b;
}

internal static void Lock⁔(/*this*/ ref noCopy _) { }
internal static void Unlock⁔(/*this*/ ref noCopy _) { }

partial struct Empty {
}

internal static @string Name⁔(/*this*/ Empty _) { return "empty"; }

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Head {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public nint N;
}
[StructLayout(LayoutKind.Explicit, Size = 4)] partial struct Small {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public byte B;
    [FieldOffset(2)] public int16 C;
}
[StructLayout(LayoutKind.Explicit, Size = 1)] partial struct Flag {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public bool OK;
}
[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Float {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public float64 F;
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Two {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] /*embed*/ internal readonly other other;
    [FieldOffset(0)] public nint N;
    [FieldOffset(8)] public nint M;
}
[StructLayout(LayoutKind.Explicit, Size = 3)] partial struct Middle {
    [FieldOffset(0)] public byte A;
    [FieldOffset(1)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(1)] public byte B;
    [FieldOffset(2)] /*embed*/ internal readonly other other;
    [FieldOffset(2)] public byte C;
}
[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Nested {
    [FieldOffset(0)] /*embed*/ internal readonly both both;
    [FieldOffset(0)] public nint N;
}
partial struct Deep {
    /*embed*/ public Head Head;
    public nint K;
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Last {
    [FieldOffset(0)] public nint N;
    [FieldOffset(8)] /*embed*/ internal readonly noCopy noCopy;
}
[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Exported {
    [FieldOffset(0)] /*embed*/ public readonly Empty Empty;
    [FieldOffset(0)] public nint N;
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Named {
    [FieldOffset(0)] public readonly Empty E;
    [FieldOffset(0)] public nint N;
    [FieldOffset(8)] public readonly Empty F;
    [FieldOffset(8)] public nint M;
}
[StructLayout(LayoutKind.Explicit, Size = 16)] partial struct Mixed {
    [FieldOffset(0)] /*embed*/ internal readonly noCopy noCopy;
    [FieldOffset(0)] public nint N;
    [FieldOffset(8)] internal nint m;
}
partial struct Array {
    /*embed*/ internal noCopy noCopy;
    public array<nint> A = new(2);
}
partial struct Text {
    /*embed*/ internal noCopy noCopy;
    public @string S;
    public nint N;
}
partial struct Generic<T> {
    /*embed*/ internal noCopy noCopy;
    public T V;
    public nint N;
}
partial struct Zeros {
    internal array<nint> z = new(0);
    /*embed*/ internal noCopy noCopy;
    public nint N;
}

public static Head NewHead(nint n) { return new Head(N: n); }
public static Head NewFull(nint n) { return new Head(new noCopy(), n); }
public static Mixed NewMixed(nint n, nint m) { return new Mixed(N: n, m: m); }
internal static nint Sum⁔(/*this*/ Mixed m) { return m.N + m.m; }

internal static void Inc⁔(/*this*/ ref Head h) {
    Head.ᏑnoCopy(ref h) = new noCopy();
    Head.ᏑnoCopy(ref h).Lock();
    h.N++;
}

public static Named NewNamed(nint n) { return new Named(N: n, M: n + 1); }
public static Named NewNamed2(nint n) { return new Named(new Empty(), n, new Empty(), n + 1); }
public static Middle NewMiddle(byte a, byte b, byte c) { return new Middle(A: a, B: b, C: c); }
public static Middle NewMiddle2(byte a, byte b, byte c) { return new Middle(a, new noCopy(), b, new other(), c); }

partial struct Mark {
}

internal static @string Set⁔(/*this*/ ref Mark _) { return "set"; }

[StructLayout(LayoutKind.Explicit, Size = 8)] partial struct Marked {
    [FieldOffset(0)] /*embed*/ public readonly Mark Mark;
    [FieldOffset(0)] public nint N;
}

partial struct OverMarked /*Marked*/;

// Go method set entry for 'OverMarked.Set()', which Marked promotes from an embedded field; OverMarked is defined over it.
internal static @string Set⁔(/*this*/ ref OverMarked recvᴛ) => Marked.ᏑMark(ref global::System.Runtime.CompilerServices.Unsafe.As<OverMarked, Marked>(ref recvᴛ)).Set();

} // end head_package
