// GoSigDims.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.ComponentModel;
using System.Text;

namespace go.golib;

/// <summary>
/// The Go array dims of a FUNC TYPE's signature: per parameter and per result, the dims an array (or a pointer to
/// one) at that position denotes, and the signature of a func type at that position, recursively.
/// </summary>
/// <remarks>
/// <para>
/// A func parameter's own dims ride <see cref="GoArrayDimsAttribute"/> (or the go2cs-gen record), read back off the
/// delegate instance. A parameter whose type is itself an unnamed func type has nothing to measure: its emitted type is
/// a bare <c>Func&lt;array&lt;uintptr&gt;, M, array&lt;uintptr&gt;&gt;</c>, shared by <c>func([2]uintptr, M) [2]uintptr</c>
/// and every other length, and a nil or not-yet-made func value has no target method to read. So the converter states
/// that func type's signature at the parameter, in Go's own spelling with each type reduced to its dims, and this is
/// the parsed form <c>abi.synthType</c> carries as descriptor cargo so <c>In(i)</c> and <c>Out(i)</c> of the nested
/// func type hand out arrays that know their length.
/// </para>
/// <para>
/// The text: <c>func(</c> slots <c>)</c>, then <c>(</c> slots <c>)</c> when a result has any. A slot is empty, an
/// array's dims outermost first (<c>[2]</c>, <c>[4][8]</c>; the pointee's for a pointer to an array), or a nested
/// signature. <c>func([2],)([2])</c> is <c>func([2]uintptr, M) [2]uintptr</c>. A channel with a direction is <c>&lt;-</c>,
/// receive only, or <c>-&gt;</c>, send only.
/// </para>
/// </remarks>
[EditorBrowsable(EditorBrowsableState.Never)]
public sealed class GoSigDims
{
    private static readonly ConcurrentDictionary<string, GoSigDims> s_parsed = new();
    private static readonly ConcurrentDictionary<(string left, string right), GoSigDims> s_unions = new();

    /// <summary>The parameters' array dims, one entry per parameter, null where none; null when no parameter has any.</summary>
    public nint[]?[]? Ins { get; }

    /// <summary>The results' array dims, one entry per result, null where none; null when no result has any.</summary>
    public nint[]?[]? Outs { get; }

    /// <summary>The signature of each func-typed parameter, null where none; null when no parameter has one.</summary>
    public GoSigDims?[]? NestedIns { get; }

    /// <summary>The signature of each func-typed result, null where none; null when no result has one.</summary>
    public GoSigDims?[]? NestedOuts { get; }

    /// <summary>The direction of each channel-typed parameter, Unstamped where none; null when no parameter has one.</summary>
    public GoChanDir[]? InDirs { get; }

    /// <summary>The direction of each channel-typed result, Unstamped where none; null when no result has one.</summary>
    public GoChanDir[]? OutDirs { get; }

    /// <summary>The canonical text (see the remarks).</summary>
    public string Text { get; }

    /// <summary>
    /// The part of the interning key this cargo adds: the nested signatures of the parameters and everything of the
    /// results, never the parameters' own dims and never the directions, which the descriptor's <c>funcParamDims</c> and
    /// its direction vectors already render. Empty when it adds nothing, so a descriptor carrying such a value keys exactly
    /// as one carrying none.
    /// </summary>
    public string KeyTail { get; }

    public GoSigDims(nint[]?[]? ins, nint[]?[]? outs, GoSigDims?[]? nestedIns, GoSigDims?[]? nestedOuts, GoChanDir[]? inDirs = null, GoChanDir[]? outDirs = null)
    {
        InDirs = noneStated(inDirs) ? null : inDirs;
        OutDirs = noneStated(outDirs) ? null : outDirs;
        Ins = allNull(ins) ? null : ins;
        Outs = allNull(outs) ? null : outs;
        NestedIns = allNull(nestedIns) ? null : nestedIns;
        NestedOuts = allNull(nestedOuts) ? null : nestedOuts;
        Text = render(Ins, NestedIns, Outs, NestedOuts, InDirs, OutDirs);
        KeyTail = NestedIns is null && Outs is null && NestedOuts is null ? "" : render(null, NestedIns, Outs, NestedOuts);
    }

    /// <summary>Whether the value states nothing at all.</summary>
    public bool IsEmpty => Ins is null && Outs is null && NestedIns is null && NestedOuts is null && InDirs is null && OutDirs is null;

    /// <summary>The array dims at input <paramref name="i"/>, or null.</summary>
    public nint[]? InDims(int i) => at(Ins, i);

    /// <summary>The array dims at result <paramref name="i"/>, or null.</summary>
    public nint[]? OutDims(int i) => at(Outs, i);

    /// <summary>The nested signature at input <paramref name="i"/>, or null.</summary>
    public GoSigDims? InSig(int i) => at(NestedIns, i);

    /// <summary>The nested signature at result <paramref name="i"/>, or null.</summary>
    public GoSigDims? OutSig(int i) => at(NestedOuts, i);

    /// <summary>
    /// The signature <paramref name="text"/> spells, interned on the text. A text that does not parse is refused by name:
    /// it is the converter's own emission, so a malformed one is a drift between the converter and this reader.
    /// </summary>
    public static GoSigDims Parse(string text) =>
        s_parsed.GetOrAdd(text, static source =>
        {
            int position = 0;
            GoSigDims parsed = parseSig(source, ref position);

            if (position != source.Length)
                throw malformed(source, position);

            return parsed;
        });

    /// <summary>
    /// What two statements of ONE func type say together: a defined type's declaration (<see cref="GoReflect.DelegateTypeDims"/>)
    /// and the method of a value of the type. Either can say less than the other: a declaration <c>P[T any] func(T) (T, [2]int)</c>
    /// has no length for a type argument <c>[3]int</c>, and a method on a generic receiver can have no record. Each slot
    /// takes the longer dims, which begin with the shorter.
    /// </summary>
    public static GoSigDims? Union(GoSigDims? left, GoSigDims? right)
    {
        if (left is null || right is null || left.Text == right.Text)
            return left ?? right;

        // Cached per pair of texts: a value's type is read far more often than there are such types.
        return s_unions.GetOrAdd((left.Text, right.Text), static (_, pair) => new GoSigDims(
            slots(pair.left.Ins, pair.right.Ins, longer), slots(pair.left.Outs, pair.right.Outs, longer),
            slots(pair.left.NestedIns, pair.right.NestedIns, Union), slots(pair.left.NestedOuts, pair.right.NestedOuts, Union),
            pair.left.InDirs ?? pair.right.InDirs, pair.left.OutDirs ?? pair.right.OutDirs), (left, right));
    }

    /// <summary>
    /// The parameters' own dims that two statements of one func type say together, by the rule of <see cref="Union"/>.
    /// One of the two arrays itself, where it says all that the other does.
    /// </summary>
    public static nint[]?[]? UnionDims(nint[]?[]? left, nint[]?[]? right)
    {
        if (left is null || right is null || covers(left, right))
            return left ?? right;

        return covers(right, left) ? right : slots(left, right, longer);

        static bool covers(nint[]?[] one, nint[]?[] other)
        {
            for (int i = 0; i < other.Length; i++)
            {
                if ((at(one, i)?.Length ?? 0) < (other[i]?.Length ?? 0))
                    return false;
            }

            return true;
        }
    }

    /// <summary>
    /// What a type carries whose elements reach a func type with this signature, `[]F`, `map[K]F`, `*F` or `chan F`: the
    /// signature as the one result of another, so that the interning key has the whole of it.
    /// </summary>
    public GoSigDims AsElement => m_asElement ??= new GoSigDims(null, null, null, [this]);

    private GoSigDims? m_asElement;

    /// <summary>The nested signature of input <paramref name="i"/> of an optional value, or null.</summary>
    public static GoSigDims? InSigOf(GoSigDims? sig, int i) => sig?.InSig(i);

    /// <summary>The nested signature of result <paramref name="i"/> of an optional value, or null.</summary>
    public static GoSigDims? OutSigOf(GoSigDims? sig, int i) => sig?.OutSig(i);

    /// <summary>The array dims of result <paramref name="i"/> of an optional value, or null.</summary>
    public static nint[]? OutDimsOf(GoSigDims? sig, int i) => sig?.OutDims(i);

    /// <summary>The key tail of an optional value: empty for none.</summary>
    public static string KeyTailOf(GoSigDims? sig) => sig?.KeyTail ?? "";

    public override string ToString() => Text;

    private static T? at<T>(T?[]? values, int i) where T : class => values is not null && i >= 0 && i < values.Length ? values[i] : null;

    private static nint[]? longer(nint[]? one, nint[]? other) => (one?.Length ?? 0) >= (other?.Length ?? 0) ? one : other;

    private static T?[]? slots<T>(T?[]? one, T?[]? other, Func<T?, T?, T?> join) where T : class
    {
        if (one is null || other is null)
            return one ?? other;

        T?[] joined = new T?[Math.Max(one.Length, other.Length)];

        for (int i = 0; i < joined.Length; i++)
            joined[i] = join(at(one, i), at(other, i));

        return joined;
    }

    private static bool allNull<T>(T?[]? values) where T : class
    {
        if (values is null)
            return true;

        foreach (T? value in values)
        {
            if (value is not null)
                return false;
        }

        return true;
    }

    private static bool noneStated(GoChanDir[]? dirs) =>
        dirs is null || !Array.Exists(dirs, static dir => dir is GoChanDir.Recv or GoChanDir.Send);

    private static string render(nint[]?[]? ins, GoSigDims?[]? nestedIns, nint[]?[]? outs, GoSigDims?[]? nestedOuts, GoChanDir[]? inDirs = null, GoChanDir[]? outDirs = null)
    {
        StringBuilder builder = new("func(");
        renderSlots(builder, ins, nestedIns, inDirs);
        builder.Append(')');

        if (outs is not null || nestedOuts is not null || outDirs is not null)
        {
            builder.Append('(');
            renderSlots(builder, outs, nestedOuts, outDirs);
            builder.Append(')');
        }

        return builder.ToString();
    }

    private static void renderSlots(StringBuilder builder, nint[]?[]? dims, GoSigDims?[]? nested, GoChanDir[]? dirs)
    {
        int count = Math.Max(Math.Max(dims?.Length ?? 0, nested?.Length ?? 0), dirs?.Length ?? 0);

        for (int i = 0; i < count; i++)
        {
            if (i > 0)
                builder.Append(',');

            if (at(nested, i) is { } sig)
            {
                builder.Append(sig.Text);
            }
            else if (at(dims, i) is { } slotDims)
            {
                foreach (nint dim in slotDims)
                    builder.Append('[').Append(dim).Append(']');
            }
            else if (dirs is not null && i < dirs.Length)
            {
                builder.Append(dirs[i] switch { GoChanDir.Recv => "<-", GoChanDir.Send => "->", _ => "" });
            }
        }
    }

    private static GoSigDims parseSig(string text, ref int position)
    {
        if (string.CompareOrdinal(text, position, "func(", 0, 5) != 0)
            throw malformed(text, position);

        position += 5;
        (List<nint[]?> ins, List<GoSigDims?> nestedIns, List<GoChanDir> inDirs) = parseSlots(text, ref position);
        List<nint[]?>? outs = null;
        List<GoSigDims?>? nestedOuts = null;
        List<GoChanDir>? outDirs = null;

        if (position < text.Length && text[position] == '(')
        {
            position++;
            (outs, nestedOuts, outDirs) = parseSlots(text, ref position);
        }

        return new GoSigDims(ins.ToArray(), outs?.ToArray(), nestedIns.ToArray(), nestedOuts?.ToArray(), inDirs.ToArray(), outDirs?.ToArray());
    }

    // The slots up to and past the closing ')'.
    private static (List<nint[]?> dims, List<GoSigDims?> nested, List<GoChanDir> dirs) parseSlots(string text, ref int position)
    {
        List<GoChanDir> dirs = [];
        List<nint[]?> dims = [];
        List<GoSigDims?> nested = [];

        if (position < text.Length && text[position] == ')')
        {
            position++;
            return (dims, nested, dirs);
        }

        while (true)
        {
            GoChanDir dir = string.CompareOrdinal(text, position, "<-", 0, 2) == 0 ? GoChanDir.Recv : string.CompareOrdinal(text, position, "->", 0, 2) == 0 ? GoChanDir.Send : GoChanDir.Unstamped;
            dirs.Add(dir);

            if (dir != GoChanDir.Unstamped)
            {
                position += 2;
                dims.Add(null);
                nested.Add(null);
            }
            else if (position < text.Length && text[position] == 'f')
            {
                nested.Add(parseSig(text, ref position));
                dims.Add(null);
            }
            else if (position < text.Length && text[position] == '[')
            {
                List<nint> slotDims = [];

                while (position < text.Length && text[position] == '[')
                {
                    int close = text.IndexOf(']', position);

                    if (close < 0 || !long.TryParse(text.AsSpan(position + 1, close - position - 1), out long dim) || dim < 0)
                        throw malformed(text, position);

                    slotDims.Add((nint)dim);
                    position = close + 1;
                }

                dims.Add(slotDims.ToArray());
                nested.Add(null);
            }
            else
            {
                dims.Add(null);
                nested.Add(null);
            }

            if (position >= text.Length)
                throw malformed(text, position);

            if (text[position] == ',')
            {
                position++;
                continue;
            }

            if (text[position] == ')')
            {
                position++;
                return (dims, nested, dirs);
            }

            throw malformed(text, position);
        }
    }

    private static InvalidOperationException malformed(string text, int position) =>
        new($"go2cs: the func signature dims \"{text}\" do not parse at offset {position}");
}
