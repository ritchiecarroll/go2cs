// GoReflect.ChanDirections.cs - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// Use of this source code is governed by an MIT-style license
// that can be found in the LICENSE file.

using System.Collections.Concurrent;
using System.Collections.Generic;
using System.Diagnostics.CodeAnalysis;
using go.golib;

namespace go;

// -------- one spelling for the direction of a channel in a type --------
//
// The direction of a channel is stated in two ways. A type that is a channel, or leads to one through pointers and channels alone, and a
// func type's own parameters and results have it beside the managed type, in the descriptor's cargo: (channel<nint>, [Recv]) is <-chan
// int. Below a slice, an array, a map or a struct there is no such place, and a descriptor carrier states it in the managed type:
// slice<RecvChanᴅ<nint>> is []<-chan int. abi.synthType brings every type it is given to that spelling (SplitChanDirections), and what
// builds a container over a type states it the other way (StateChanDirections), so that one Go type has one descriptor.

public static partial class GoReflect
{
    private static readonly ConcurrentDictionary<Type, (Type type, GoChanDir[] stated)> s_splitChans = new();
    private static readonly ConcurrentDictionary<Type, (Type type, GoChanDir[]? ins, GoChanDir[]? outs)> s_splitFuncs = new();

    /// <summary>
    /// Takes the carriers off the way from <paramref name="type"/> to a channel, through pointers and channels, and off a func type's own
    /// parameters and results, into the directions beside it. What a carrier states wins over a direction that is given.
    /// </summary>
    public static void SplitChanDirections(ref Type type, ref GoChanDir[]? chain, ref GoChanDir[]? ins, ref GoChanDir[]? outs)
    {
        // A defined func type records what its delegate does not say.
        if (!type.IsGenericType && typeof(Delegate).IsAssignableFrom(type) && DefinedShape(type) is { } shape)
        {
            (_, GoChanDir[]? recordedIns, GoChanDir[]? recordedOuts) = s_splitFuncs.GetOrAdd(shape, static key => splitFunc(key));

            ins = merge(recordedIns, ins);
            outs = merge(recordedOuts, outs);
            return;
        }

        if (!type.IsConstructedGenericType)
            return;

        if (typeof(Delegate).IsAssignableFrom(type))
        {
            (Type func, GoChanDir[]? statedIns, GoChanDir[]? statedOuts) = s_splitFuncs.GetOrAdd(type, static key => splitFunc(key));

            type = func;
            ins = merge(statedIns, ins);
            outs = merge(statedOuts, outs);
            return;
        }

        (Type plain, GoChanDir[] stated) = s_splitChans.GetOrAdd(type, static key =>
        {
            List<GoChanDir> directions = [];
            Type split = splitChans(key, directions);

            return (split, [.. directions]);
        });

        if (plain == type)
            return;

        type = plain;
        chain = merge(stated, chain);
    }

    private static GoChanDir[]? merge(GoChanDir[]? stated, GoChanDir[]? given)
    {
        if (stated is null || given is null)
            return stated ?? given;

        GoChanDir[] merged = new GoChanDir[Math.Max(stated.Length, given.Length)];

        for (int i = 0; i < merged.Length; i++)
            merged[i] = i < stated.Length && stated[i] != GoChanDir.Unstamped ? stated[i] : i < given.Length ? given[i] : GoChanDir.Unstamped;

        return merged;
    }

    [UnconditionalSuppressMessage("AOT", "IL3050", Justification = "A channel and a pointer over a type whose container the program holds: their code is compiled with it.")]
    [UnconditionalSuppressMessage("Trimming", "IL2055", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    private static Type splitChans(Type type, List<GoChanDir> directions)
    {
        if (!type.IsConstructedGenericType)
            return type;

        GoChanDir carried = ChanCarrierDirection(type);
        Type definition = type.GetGenericTypeDefinition();

        if (carried == GoChanDir.Unstamped && definition != typeof(channel<>) && definition != typeof(ж<>))
            return type;

        if (definition != typeof(ж<>))
            directions.Add(carried);

        Type element = type.GetGenericArguments()[0];
        Type split = splitChans(element, directions);

        return carried != GoChanDir.Unstamped ? typeof(channel<>).MakeGenericType(split) : split == element ? type : definition.MakeGenericType(split);
    }

    [UnconditionalSuppressMessage("AOT", "IL3050", Justification = "A channel over the element of a carrier the program's own signature names: only its type is asked for, to name the func's. Published natively, such func types over eight structs that stand in no other channel print, compare and take apart as in Go.")]
    private static (Type, GoChanDir[]?, GoChanDir[]?) splitFunc(Type type)
    {
        if (!TryFuncShape(type, out Type[]? ins, out Type[]? outs, out bool isVariadic) || !(System.Array.Exists(ins, isCarrier) || System.Array.Exists(outs, isCarrier)))
            return (type, null, null);

        GoChanDir[] inDirections = take(ins), outDirections = take(outs);

        return (MakeGoFuncType(ins, outs, isVariadic), inDirections, outDirections);

        static bool isCarrier(Type position) => ChanCarrierDirection(position) != GoChanDir.Unstamped;

        static GoChanDir[] take(Type[] positions)
        {
            GoChanDir[] directions = new GoChanDir[positions.Length];

            for (int i = 0; i < positions.Length; i++)
            {
                directions[i] = ChanCarrierDirection(positions[i]);

                if (directions[i] != GoChanDir.Unstamped)
                    positions[i] = typeof(channel<>).MakeGenericType(positions[i].GetGenericArguments()[0]);
            }

            return directions;
        }
    }

    /// <summary>
    /// <paramref name="type"/> with a carrier for each direction that stands beside it, as a container over it names its element:
    /// <c>channel&lt;nint&gt;</c> of the chain <c>[Recv]</c> is <c>RecvChan&#x1D05;&lt;nint&gt;</c>.
    /// </summary>
    [UnconditionalSuppressMessage("AOT", "IL3050", Justification = "A carrier is an interface, which has no code.")]
    [UnconditionalSuppressMessage("Trimming", "IL2055", Justification = GoTypeRegistry.RegisteredTypeJustification)]
    public static Type StateChanDirections(Type type, GoChanDir[]? chain, GoChanDir[]? ins, GoChanDir[]? outs)
    {
        if (ins is not null || outs is not null)
        {
            // A defined func type declares its own.
            if (!type.IsConstructedGenericType || !TryFuncShape(type, out Type[]? inTypes, out Type[]? outTypes, out bool isVariadic))
                return type;

            for (int i = 0; i < inTypes.Length; i++)
                inTypes[i] = state(inTypes[i], ins is not null && i < ins.Length ? [ins[i]] : null, 0);

            for (int i = 0; i < outTypes.Length; i++)
                outTypes[i] = state(outTypes[i], outs is not null && i < outs.Length ? [outs[i]] : null, 0);

            return MakeGoFuncType(inTypes, outTypes, isVariadic);
        }

        return state(type, chain, 0);

        static Type state(Type type, GoChanDir[]? chain, int at)
        {
            if (chain is null || at >= chain.Length || !type.IsConstructedGenericType)
                return type;

            Type definition = type.GetGenericTypeDefinition();

            if (definition == typeof(ж<>))
                return state(type.GetGenericArguments()[0], chain, at) is var pointee && pointee == type.GetGenericArguments()[0] ? type : definition.MakeGenericType(pointee);

            if (definition != typeof(channel<>))
                return type;

            Type element = state(type.GetGenericArguments()[0], chain, at + 1);

            CarrierUse.Any = true;

            return (chain[at] switch
            {
                GoChanDir.Recv => typeof(RecvChanᴅ<>),
                GoChanDir.Send => typeof(SendChanᴅ<>),
                _ => definition
            }).MakeGenericType(element);
        }
    }
}
