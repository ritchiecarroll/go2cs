// FieldPlaces.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;

namespace go.golib;

// THE NUMBER OF A FIELD OF A VALUE THAT HOLDS REFERENCES.
//
// `uintptr(unsafe.Pointer(&t.n)) - uintptr(unsafe.Pointer(&t))` is n's offset in Go. Where t holds a string, t itself has no
// address here and its number is an order token (its allocation's base plus a Go offset), while n's bytes do have an address:
// the difference of the two was nonsense, n's number changed when the collector moved t, and a map keyed on it lost its
// entries. So the number of such a field is its token too (ж.cs, NumberIsItsPlace), and the numbers of all the parts of one
// variable are at the distances Go puts them at.
//
// Such a number names no memory. A pointer made from it is the field again (ж<T>.FromNumber), and where one is handed to
// the kernel or to C, the field is held still and its own address is handed over instead (HoldForCall): never a copy, since
// a futex word or a word the kernel writes later must be the program's own.
internal static class FieldPlaces
{
    // THE NUMBER OF A VARIABLE IS THE NUMBER OF ITS FIRST FIELD, in Go as here, and a door is handed the number alone. A
    // variable that has no address crosses as a copy at Go's layout, and a field as its own memory, so a door must know which
    // the program converted. The argument of a system call is converted in the call (unsafe's rule 4), so each thread
    // remembers its last few conversions, and what a number was made from last is what it means.
    private const int Remembered = 8;

    private sealed class Recent
    {
        internal readonly nuint[] Numbers = new nuint[Remembered];
        internal readonly bool[] Field = new bool[Remembered];
        internal int Next;
    }

    [ThreadStatic] private static Recent? t_recent;

    // They belong to the goroutine that made them.
    private static readonly bool s_recentReset = GoroutineThreadState.Register(static () => t_recent?.Numbers.AsSpan().Clear());

    // `number` was just made from `value`, a variable, an element or a field with no address of its own.
    internal static void NoteWhole(nuint number, object value)
    {
        note(number, field: false);

        if (value is IFieldHolder { FieldSource: not null })
            RememberRoot(value);
    }

    private static void note(nuint number, bool field)
    {
        Recent recent = t_recent ??= new Recent();
        int last = (recent.Next + Remembered - 1) % Remembered;

        if (recent.Numbers[last] == number && recent.Field[last] == field)
            return;

        recent.Numbers[recent.Next] = number;
        recent.Field[recent.Next] = field;
        recent.Next = (recent.Next + 1) % Remembered;
    }

    // Registers `number` for `field`, the pointer it was made from. The variable the field is in is remembered as well, by its
    // allocation: a number may be moved to another field, or outlive the pointer to this one.
    internal static nuint Register(nuint number, object field)
    {
        note(number, field: true);
        ManagedPointerTokens.Register(number, field);

        RememberRoot(field);
        return number;
    }

    internal static void RememberRoot(object field)
    {
        object root = HeldArrays.RootOf(field);

        if (root is IPlainHeapRoot { IsPlainHeapRoot: true } && root is INilPointer { PointerOrderToken: var start })
            ElementStorages.RememberVariable(start, root);
        else if (root is IElementStorageAnchor anchor && root is INilPointer { PointerOrderToken: var element })
            anchor.RememberStorage(element);
    }

    // The place of a pointer cut or moved from such a field while it was held still.
    internal static nuint RegisterDerived(object pointer, INilPointer source)
    {
        _ = source.Number(); // a pointer made from the number finds the variable by its field

        return NativeDerivation.NumberOf(pointer);
    }

    // The number of an unsafe.Pointer that names `source` by `address`, where that is not the address: the place of a number
    // field, and the order token of a value that holds references, whose address changes when the collector moves it. Else 0.
    internal static nuint NumberOf(IGoReflectBox source, nuint address) =>
        source is IFieldHolder { NumberIsItsPlace: true } ? ((INilPointer)source).Number() :
        source.StorageKind is PointerStorage.None && ((INilPointer)source).StableAddress() is var token && ManagedPointerTokens.IsTaggedToken(token) ? token : 0;

    /// <summary>
    /// The hold on the field <paramref name="number"/> names, and in <paramref name="address"/> where its bytes are for as
    /// long as the hold lives; <c>null</c> for a number that names no such field.
    /// </summary>
    internal static FieldHold? HoldAt(nuint number, out nuint address)
    {
        address = 0;

        if (!ManagedPointerTokens.IsTaggedToken(number))
            return null;

        if (ManagedPointerTokens.ResolveWhere(number, holdOf) is FieldHold hold)
        {
            address = hold.Address;
            return hold;
        }

        // A number moved from another place in the variable, or whose own pointer is collected.
        if (ElementStorages.Element(number, out nuint offset) is { } storage && plainHold(storage, offset, out nuint inside) is { } moved)
        {
            address = moved.Address + inside;
            return moved;
        }

        if (!ManagedPointerTokens.IsTokenArithmetic(number) || ManagedPointerTokens.ResolveArithmeticBase(number, out offset) is null)
            return null;

        nuint into = 0;

        if (ManagedPointerTokens.ResolveWhere(number - offset, box => plainHold(box, offset, out into)) is not FieldHold named)
            return null;

        address = named.Address + into;
        return named;
    }

    // The hold on the field a pointer names, or null where the pointer's number is its address or the pointer holds the field itself.
    internal static FieldHold? HoldOf(object pointer) =>
        pointer is IFieldHolder { NumberIsItsPlace: true } ? holdOf(pointer) as FieldHold : null;

    private static object? holdOf(object box) =>
        box is not IFieldHolder field ? null :
        (ReinterpretAliasing.UltimateRoot(box) as IFieldHolder)?.HoldField(box) ?? field.HoldField(box);

    // The variable, the element or the field whose number `number` is, or null: the last pointer made there, or the place itself.
    internal static object? NamedBy(nuint number)
    {
        if (!ManagedPointerTokens.IsTaggedToken(number))
            return null;

        if (ManagedPointerTokens.Resolve(number) is { } box)
            return box;

        if (ElementStorages.Element(number, out nuint offset) is not { } variable)
            return null;

        return offset == 0 ? variable : GoReflect.PlainFieldAt(variable, offset, out nuint inside) is { } field && inside == 0 ? field : null;
    }

    // The hold on the number field `offset` bytes into `variable`, and how far into the field that is.
    private static FieldHold? plainHold(object variable, nuint offset, out nuint inside)
    {
        inside = 0;
        return GoReflect.PlainFieldAt(variable, offset, out inside) is { } field ? holdOf(field) as FieldHold : null;
    }

    /// <summary>
    /// The hold on the field a number handed to the kernel or to C names, for the length of the call, and its address; or
    /// <c>null</c> where the number is a variable's, which crosses as a copy, or names nothing here.
    /// </summary>
    internal static object? HoldForCall(nuint number, out nuint address)
    {
        // What the program stored in C's memory is there before the kernel or C reads it, or gives the memory back.
        PointerWordView.StoreUnsaid();

        address = 0;

        if (!ManagedPointerTokens.IsTaggedToken(number))
            return null;

        bool field = false, whole = false;

        if (t_recent is { } recent)
        {
            for (int i = 0; i < Remembered; i++)
            {
                if (recent.Numbers[i] != number)
                    continue;

                field |= recent.Field[i];
                whole |= !recent.Field[i];
            }
        }

        if (whole && !field)
            return null;

        // Both, or neither: the program keeps the number, or another thread made it. A variable that can cross as a copy does,
        // since the callee may read or write past its first field.
        if (whole == field && ManagedPointerTokens.ResolveWhere(number, static box => box is IGoReflectBox { StorageKind: PointerStorage.None } && NativeStructMarshal.Crosses(box) ? box : null) is not null)
            return null;

        return HoldAt(number, out address);
    }

    /// <summary>
    /// Puts the address of the field in the place of each number in <paramref name="args"/> that names one, for a call to the
    /// kernel or to C. The caller keeps the answer alive (<see cref="GC.KeepAlive"/>) until the call has returned.
    /// </summary>
    internal static object? HoldArguments(Span<nuint> args)
    {
        object? holds = null;

        for (int i = 0; i < args.Length; i++)
        {
            if (HoldForCall(args[i], out nuint address) is not { } hold)
                continue;

            args[i] = address;
            holds = holds is null ? hold : (holds, hold);
        }

        return holds;
    }

    // The first field of the variable `box` points to that has no reference in it, as deep as it takes, where the variable holds references: its bytes are
    // the variable's first. Null where the first field holds one.
    internal static object? FirstHeldField(object box)
    {
        for (int depth = 0; depth < 32; depth++)
        {
            if (ReinterpretAliasing.UltimateRoot(box) is not IFieldHolder { RootHoldsReferences: true } holder)
                return null;

            if (!holder.PointeeHoldsReferences)
                return box;

            if (GoReflect.PointeeTypeOfValue(holder) is not { } type || GoReflect.GoFieldOffsets(type) is not { Length: > 0 } offsets)
                return null;

            // Fields of no size may lie there as well, ahead of it.
            int first = System.Array.FindLastIndex(offsets, static offset => offset == 0);

            if (!GoReflect.TryFieldAliasBox(holder, GoReflect.GoFields(type)[first], out object? alias))
                return null;

            box = alias;
        }

        return null;
    }

    // The end of the fields of `holder`, a struct that holds references, that follow the one at [start, end) as Go lays them: each has no
    // reference in it, and is as far from that one as in Go. The CLR may order the fields of such a struct otherwise, and an array that
    // golib keeps apart is a reference here. Looked for only as far as `wanted`.
    internal static nuint EndOfRun(IFieldHolder holder, nuint start, nuint end, nuint wanted)
    {
        if (GoReflect.PointeeTypeOfValue(holder) is not { } type || GoReflect.GoFieldOffsets(type) is not { } offsets)
            return end;

        GoReflect.GoFieldInfo[] fields = GoReflect.GoFields(type);
        nuint first = 0;
        int at = -1;

        for (int i = 0; i < fields.Length && end < wanted; i++)
        {
            if (!GoReflect.TryFieldAliasBox(holder, fields[i], out object? alias) || alias is not IFieldHolder { PointeeHoldsReferences: false } field)
            {
                if (at >= 0)
                    break;

                continue;
            }

            field.Slot(out nuint low, out nuint high);

            if (at < 0)
            {
                if (low == start && high == end)
                    (first, at) = (low, i);
            }
            else if (low - first == (nuint)(offsets[i] - offsets[at]) && low >= end)
                end = high;
            else
                break;
        }

        return end;
    }
}
