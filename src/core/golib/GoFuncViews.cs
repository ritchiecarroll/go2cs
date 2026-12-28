// GoFuncViews.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System;
using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using System.Linq;
using System.Linq.Expressions;
using System.Reflection;
using System.Runtime.CompilerServices;

namespace go.golib;

/// <summary>
/// A func value called as a func of another type, which Go does by reading a func variable through a pointer to the other type
/// (<see cref="FuncViewBox{TDst}"/>).
/// </summary>
/// <remarks>
/// <para>
/// In Go the call passes registers, one for each number, pointer or word of a header, and does not look at the types. So each
/// parameter and result is the same bits under the other type wherever the two take the same registers with values of the same
/// widths: an int as a uint64, a *T as an unsafe.Pointer, a []int as a []uint, a struct as another of the same parts. Here the func made calls the
/// one held and converts each value so.
/// </para>
/// <para>
/// Every other pair is refused by name when the func is read. An int where the func takes a float64, or a
/// <c>struct{ lo, hi int32 }</c> where it takes a uint64, is passed in another register or in two, so Go's func reads what
/// some earlier code left there. An interface with methods and one without, two slices of elements that .NET lays out differently and
/// two arrays do ride the same way in Go, and are refused too.
/// </para>
/// </remarks>
internal static class GoFuncViews
{
    // The func each one made here calls. A view of a view goes back to the first func, and golib's names and traces see that one.
    private static readonly ConditionalWeakTable<Delegate, Delegate> s_viewed = new();

    // The views of a func by their type, so reading one variable again gives the same func, and costs no second one.
    private static readonly ConditionalWeakTable<Delegate, ConcurrentDictionary<Type, Delegate>> s_views = new();

    private static readonly ConcurrentDictionary<(Type From, Type To), Func<Delegate, Delegate>> s_factories = new();

    private static bool s_any;

    /// <summary>The func that <paramref name="fn"/>, made here, calls; null for every other func.</summary>
    internal static Delegate? Viewed(Delegate fn) => s_any && s_viewed.TryGetValue(fn, out Delegate? viewed) ? viewed : null;

    /// <summary><paramref name="fn"/> as a func of the C# type <paramref name="to"/>; nil stays nil.</summary>
    internal static Delegate? As(Delegate? fn, Type to)
    {
        if (fn is null || fn.GetType() == to)
            return fn;

        fn = Viewed(fn) ?? fn;

        if (fn.GetType() == to)
            return fn;

        ConcurrentDictionary<Type, Delegate> views = s_views.GetValue(fn, static _ => new ConcurrentDictionary<Type, Delegate>());

        if (views.TryGetValue(to, out Delegate? view))
            return view;

        view = views.GetOrAdd(to, s_factories.GetOrAdd((fn.GetType(), to), static pair => FactoryOf(pair.From, pair.To))(fn));
        s_any = true;
        s_viewed.AddOrUpdate(view, fn);
        return view;
    }

    [UnconditionalSuppressMessage("Trimming", "IL2026", Justification = "The members named are the fields of a System.ValueTuple, which the attributes below keep.")]
    [UnconditionalSuppressMessage("Trimming", "IL2072", Justification = "A System.ValueTuple is a struct, made without a constructor.")]
    [UnconditionalSuppressMessage("Trimming", "IL2075", Justification = "The fields are those of a System.ValueTuple, which the attributes below keep.")]
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicFields, typeof(ValueTuple<,>))]
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicFields, typeof(ValueTuple<,,>))]
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicFields, typeof(ValueTuple<,,,>))]
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicFields, typeof(ValueTuple<,,,,>))]
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicFields, typeof(ValueTuple<,,,,,>))]
    [DynamicDependency(DynamicallyAccessedMemberTypes.PublicFields, typeof(ValueTuple<,,,,,,>))]
    private static Func<Delegate, Delegate> FactoryOf(Type from, Type to)
    {
        MethodInfo call = GoReflect.DelegateInvoke(from)!;
        MethodInfo made = GoReflect.DelegateInvoke(to)!;

        ParameterInfo[] parameters = made.GetParameters();
        ParameterInfo[] called = call.GetParameters();

        Type[] results = ResultsOf(made.ReturnType);
        Type[] calledResults = ResultsOf(call.ReturnType);

        if (parameters.Length != called.Length || results.Length != calledResults.Length)
            throw Refusal(from, to, "they have another number of parameters or results");

        ParameterExpression held = Expression.Parameter(typeof(Delegate), "held");
        ParameterExpression[] arguments = new ParameterExpression[parameters.Length];
        Expression[] passed = new Expression[parameters.Length];
        bool sameSignature = made.ReturnType == call.ReturnType;

        for (int i = 0; i < parameters.Length; i++)
        {
            (Type given, Type taken) = (parameters[i].ParameterType, called[i].ParameterType);

            // A variadic parameter's `params` span rides no expression tree.
            if (given.IsByRefLike || taken.IsByRefLike)
                throw Refusal(from, to, "a variadic func is not supported");

            arguments[i] = Expression.Parameter(given);
            passed[i] = Converted(arguments[i], taken) ?? throw Mismatch(from, to, given, taken);
            sameSignature &= given == taken;
        }

        // Two C# delegate types of one Go signature, `type hashFunc func(uint64) uintptr`: the func's own method, under the other type.
        if (sameSignature)
            return fn => (Delegate.CreateDelegate(to, fn.Target, fn.Method, throwOnBindFailure: false) ?? Delegate.CreateDelegate(to, fn, call))!;

        Expression body = Expression.Invoke(Expression.Convert(held, from), passed);

        // The call is never the last thing done, so the JIT makes no tail call of it: runtime.Caller settles the line of the call to this
        // func by the frame that stands inside it, which a tail call would replace by one of the other type.
        if (calledResults.Length == 0)
        {
            ParameterExpression done = Expression.Variable(typeof(bool));
            body = Expression.Block(typeof(void), [done], body, Expression.Assign(done, Expression.Constant(true)));
        }
        else if (calledResults.Length == 1)
        {
            ParameterExpression result = Expression.Variable(call.ReturnType);
            body = Expression.Block([result], Expression.Assign(result, body), Converted(result, results[0]) ?? throw Mismatch(from, to, results[0], calledResults[0]));
        }
        else
        {
            ParameterExpression all = Expression.Variable(call.ReturnType);
            MemberBinding[] each = new MemberBinding[results.Length];

            for (int i = 0; i < results.Length; i++)
            {
                Expression result = Converted(Expression.Field(all, $"Item{i + 1}"), results[i]) ?? throw Mismatch(from, to, results[i], calledResults[i]);
                each[i] = Expression.Bind(made.ReturnType.GetField($"Item{i + 1}")!, result);
            }

            // The tuple is filled field by field: Native AOT keeps no constructor of it for reflection.
            body = Expression.Block([all], Expression.Assign(all, body), Expression.MemberInit(Expression.New(made.ReturnType), each));
        }

        return Expression.Lambda<Func<Delegate, Delegate>>(Expression.Convert(Expression.Lambda(to, body, arguments), typeof(Delegate)), held).Compile();
    }

    // The results of a Go func, which several share in a tuple. One of eight or more nests in its last field, so it counts as one
    // result, which no other type stands for.
    private static Type[] ResultsOf(Type type) =>
        type == typeof(void) ? [] :
        type.IsGenericType && type.FullName!.StartsWith("System.ValueTuple`", StringComparison.Ordinal) && type.GetGenericArguments() is { Length: < 8 } results ? results : [type];

    // value as a `to`, or null where Go passes the two in other registers.
    private static Expression? Converted(Expression value, Type to)
    {
        Type from = value.Type;

        if (from == to)
            return value;

        if (PassedAlike(from, to) is not true)
            return null;

        MethodInfo? how =
            IsPointer(from) && IsPointer(to) ? s_pointerAs :
            RuntimeHelpers.SizeOf(from.TypeHandle) != RuntimeHelpers.SizeOf(to.TypeHandle) ? null :
            !NativeStructMarshal.ContainsReferences(from) && !NativeStructMarshal.ContainsReferences(to) ? s_bitsAs :
            ReinterpretAliasing.SoleField(from) == ReinterpretAliasing.SoleField(to) ? s_wrappedAs :
            from.IsValueType && to.IsValueType && ((GoTypeOps.IStorageViews)GoTypeOps.Of(to)).Aliases(GoTypeOps.Of(from).NewBox(null)) ? s_storageAs : null;

        if (how is null)
            return null;

        if (how != s_pointerAs && RuntimeFeature.IsDynamicCodeCompiled && from.IsValueType && to.IsValueType)
            return Expression.Call(BitCastOf(from, to), value);

        return Expression.Convert(Expression.Call(how, Expression.Convert(value, typeof(object)), Expression.Constant(to, typeof(Type))), to);
    }

    // Whether Go passes the two in the same registers; null where the parts of one are not known.
    private static bool? PassedAlike(Type one, Type other)
    {
        List<(char Class, nint Size)> parts = [], otherParts = [];
        return AddParts(one, parts) && AddParts(other, otherParts) ? parts.SequenceEqual(otherParts) : null;
    }

    // The registers Go passes a value of type in: 'i' for a whole number or a bool, 'f' for a float, 'p' for an address. False for a
    // type whose parts are not known, or that Go passes on the stack.
    private static bool AddParts(Type type, List<(char Class, nint Size)> parts)
    {
        nint kind = GoReflect.KindOf(type);

        switch (kind)
        {
            case GoReflect.Bool or GoReflect.Int or GoReflect.Int8 or GoReflect.Int16 or GoReflect.Int32 or GoReflect.Int64 or
                 GoReflect.Uint or GoReflect.Uint8 or GoReflect.Uint16 or GoReflect.Uint32 or GoReflect.Uint64 or GoReflect.Uintptr:
                parts.Add(('i', GoReflect.GoSizeOf(type)));
                return true;
            case GoReflect.Float32 or GoReflect.Float64:
                parts.Add(('f', GoReflect.GoSizeOf(type)));
                return true;
            case GoReflect.Complex64 or GoReflect.Complex128:
                parts.Add(('f', GoReflect.GoSizeOf(type) / 2));
                parts.Add(('f', GoReflect.GoSizeOf(type) / 2));
                return true;
            case GoReflect.Pointer or GoReflect.UnsafePointer or GoReflect.Map or GoReflect.Chan or GoReflect.Func:
                parts.Add(('p', 8));
                return true;
            case GoReflect.String:
                parts.AddRange([('p', 8), ('i', 8)]);
                return true;
            case GoReflect.Slice:
                parts.AddRange([('p', 8), ('i', 8), ('i', 8)]);
                return true;
            case GoReflect.Interface:
                parts.AddRange([('p', 8), ('p', 8)]);
                return true;
            case GoReflect.Struct:
                foreach (Type field in ReinterpretAliasing.FieldTypes(type))
                {
                    if (!AddParts(field, parts))
                        return false;
                }

                return true;
            default:
                return false;
        }
    }

    private static bool IsPointer(Type type) => GoReflect.KindOf(type) is var kind && (kind == GoReflect.Pointer || kind == GoReflect.UnsafePointer);

    private static readonly MethodInfo s_pointerAs = ((Func<object?, Type, object?>)PointerAs).Method;
    private static readonly MethodInfo s_bitsAs = ((Func<object, Type, object>)BitsAs).Method;
    private static readonly MethodInfo s_wrappedAs = ((Func<object?, Type, object?>)WrappedAs).Method;
    private static readonly MethodInfo s_storageAs = ((Func<object, Type, object?>)StorageAs).Method;

    [UnconditionalSuppressMessage("AOT", "IL3050", Justification = "Asked under RuntimeFeature.IsDynamicCodeCompiled alone.")]
    [UnconditionalSuppressMessage("Trimming", "IL2060", Justification = "Unsafe.BitCast's type parameters ask for no members.")]
    private static MethodInfo BitCastOf(Type from, Type to) => typeof(Unsafe).GetMethod(nameof(Unsafe.BitCast))!.MakeGenericMethod(from, to);

    // `(*U)(unsafe.Pointer(p))`, or `unsafe.Pointer(p)`; p stays nil.
    private static object? PointerAs(object? pointer, Type to)
    {
        if (pointer is IUnsafePointer)
        {
            nuint word = HeaderPointer.WordOf(pointer, out object? carried);

            return !to.IsGenericType ? pointer : word == 0
                ? GoTypeOps.Of(to.GetGenericArguments()[0]).NilBox()
                : ((GoTypeOps.IStorageViews)GoTypeOps.Of(to.GetGenericArguments()[0])).AtWord(word, carried);
        }

        return HeaderPointer.FactoryOf(to)!(pointer is INilPointer { IsNilPointer: false } ? pointer : null) ?? GoTypeOps.Of(to.GetGenericArguments()[0]).NilBox();
    }

    // The same bytes as a value without references. Where code can be compiled at run time, Unsafe.BitCast does it.
    [UnconditionalSuppressMessage("Trimming", "IL2067", Justification = "A Go value type: no constructor is run.")]
    private static object BitsAs(object value, Type to)
    {
        object made = RuntimeHelpers.GetUninitializedObject(to);
        int size = RuntimeHelpers.SizeOf(to.TypeHandle);

        System.Runtime.InteropServices.MemoryMarshal.CreateSpan(ref BytesOf(value), size)
            .CopyTo(System.Runtime.InteropServices.MemoryMarshal.CreateSpan(ref BytesOf(made), size));

        return made;
    }

    private static ref byte BytesOf(object boxed) => ref Unsafe.As<Bytes>(boxed).First;

    private sealed class Bytes
    {
        internal byte First;
    }

    // Two types over one, `type name string` and a string: out of the fields of the one, into the fields of the other.
    [UnconditionalSuppressMessage("Trimming", "IL2067", Justification = "A Go value type: no constructor is run.")]
    [UnconditionalSuppressMessage("Trimming", "IL2070", Justification = "The fields are those of a type SoleField has read.")]
    private static object? WrappedAs(object? value, Type to)
    {
        Type inner = ReinterpretAliasing.SoleField(to);

        while (value is not null && value.GetType() != inner && !inner.IsInstanceOfType(value))
            value = FieldOf(value.GetType()).GetValue(value);

        return Wrap(to);

        object? Wrap(Type type)
        {
            if (type == inner)
                return value;

            FieldInfo field = FieldOf(type);
            object made = RuntimeHelpers.GetUninitializedObject(type);
            field.SetValue(made, Wrap(field.FieldType));
            return made;
        }

        static FieldInfo FieldOf(Type type) => type.GetFields(BindingFlags.Instance | BindingFlags.Public | BindingFlags.NonPublic)[0];
    }

    // Any other two types of one storage, a []int and a []uint: what a variable of the one reads as through a pointer to the other.
    private static object? StorageAs(object value, Type to) =>
        ((IGoReflectBox)((GoTypeOps.IStorageViews)GoTypeOps.Of(to)).View(GoTypeOps.Of(value.GetType()).NewBox(value))!).ReadBoxSlot();

    private static PanicException Mismatch(Type from, Type to, Type given, Type taken) =>
        Refusal(from, to, $"{GoReflect.GoTypeName(given)} and {GoReflect.GoTypeName(taken)} " +
            (PassedAlike(given, taken) is false ? "are not passed in the same registers" : "do not convert into each other"));

    private static PanicException Refusal(Type from, Type to, string why) =>
        new($"go2cs: a {GoReflect.GoTypeName(from)} cannot be called as a {GoReflect.GoTypeName(to)}: {why}");
}
