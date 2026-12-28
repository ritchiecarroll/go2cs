// SPDX-License-Identifier: MIT
// Copyright (c) 2021-2026 The go2cs Authors

namespace go.github.com.ritchiecarroll;

partial class hashset_package {

partial struct HashSet<T> /*map[T, EmptyStruct]*/;

public static HashSet<T> NewHashSet<T>(slice<T> items) {
    var hs = new HashSet<T>(len(items));
    hs.UnionWith(items);
    return hs;
}

internal static bool Add⁔<T>(/*this*/ HashSet<T> hs, T item) {
    item = item.ΔCopy();

    if (hs.Contains(item)) {
        return false;
    }

    hs[item] = new EmptyStruct();
    return true;
}

internal static bool Remove⁔<T>(/*this*/ HashSet<T> hs, T item) {
    item = item.ΔCopy();

    if (hs.Contains(item)) {
        delete(hs, item);
        return true;
    }

    return false;
}

internal static nint RemoveWhere⁔<T>(/*this*/ HashSet<T> hs, Func<T, bool> predicate) {
    nint removedCount = default;

    foreach (var (kᴛ1, _) in hs) {
        var k = kᴛ1.ΔCopy();

        if (predicate(k) && hs.Remove(k)) {
            removedCount++;
        }
    }

    return removedCount;
}

internal static bool IsEmpty⁔<T>(/*this*/ HashSet<T> hs) {
    return len(hs) == 0;
}

internal static void Clear⁔<T>(/*this*/ HashSet<T> hs) {
    clear(hs);
}

internal static bool Contains⁔<T>(/*this*/ HashSet<T> hs, T item) {
    var (_, ok) = hs[item, ꟷ];
    return ok;
}

internal static slice<T> Keys⁔<T>(/*this*/ HashSet<T> hs) {
    var keys = new slice<T>(len(hs));
    nint i = 0;

    foreach (var (k, _) in hs) {
        assign(ref keys[i], k);
        i++;
    }

    return keys;
}

internal static void ExceptWith⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    foreach (var (_, vᴛ1) in range(other)) {
        var v = vᴛ1.ΔCopy();

        delete(hs, v);
    }
}

internal static void ExceptWithSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    hs.ExceptWith(other.Keys());
}

internal static void SymmetricExceptWith⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    hs.SymmetricExceptWithSet(NewHashSet<T>(other));
}

internal static void SymmetricExceptWithSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (hs.IsEmpty()) {
        hs.UnionWithSet(other);
        return;
    }

    foreach (var (_, vᴛ1) in range(other.Keys())) {
        var v = vᴛ1.ΔCopy();

        if (!hs.Remove(v)) {
            hs.Add(v);
        }
    }
}

internal static void IntersectWith⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    hs.IntersectWithSet(NewHashSet<T>(other));
}

internal static void IntersectWithSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (len(hs) == 0) {
        return;
    }

    if (len(other) == 0) {
        hs.Clear();
        return;
    }

    foreach (var (kᴛ1, _) in hs) {
        var k = kᴛ1.ΔCopy();

        if (!other.Contains(k)) {
            hs.Remove(k);
        }
    }
}

internal static void UnionWith⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    foreach (var (_, v) in range(other)) {
        hs.Add(v);
    }
}

internal static void UnionWithSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    hs.UnionWith(other.Keys());
}

internal static bool SetEquals⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    return hs.SetEqualsSet(NewHashSet<T>(other));
}

internal static bool SetEqualsSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (len(hs) != len(other)) {
        return false;
    }

    foreach (var (k, _) in other) {
        if (!hs.Contains(k)) {
            return false;
        }
    }

    return true;
}

internal static bool Overlaps⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    if (hs.IsEmpty()) {
        return false;
    }

    foreach (var (_, v) in range(other)) {
        if (hs.Contains(v)) {
            return true;
        }
    }

    return false;
}

internal static bool OverlapsSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    return hs.Overlaps(other.Keys());
}

internal static bool IsSubsetOf⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    return hs.IsSubsetOfSet(NewHashSet<T>(other));
}

internal static bool IsSubsetOfSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (hs.IsEmpty()) {
        return true;
    }

    if (len(hs) > len(other)) {
        return false;
    }

    foreach (var (k, _) in hs) {
        if (!other.Contains(k)) {
            return false;
        }
    }

    return true;
}

internal static bool IsProperSubsetOf⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    return hs.IsProperSubsetOfSet(NewHashSet<T>(other));
}

internal static bool IsProperSubsetOfSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (hs.IsEmpty()) {
        return len(other) > 0;
    }

    if (len(hs) >= len(other)) {
        return false;
    }

    foreach (var (k, _) in hs) {
        if (!other.Contains(k)) {
            return false;
        }
    }

    return true;
}

internal static bool IsSupersetOf⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    return hs.IsSupersetOfSet(NewHashSet<T>(other));
}

internal static bool IsSupersetOfSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (len(other) == 0) {
        return true;
    }

    if (len(other) > len(hs)) {
        return false;
    }

    foreach (var (k, _) in other) {
        if (!hs.Contains(k)) {
            return false;
        }
    }

    return true;
}

internal static bool IsProperSupersetOf⁔<T>(/*this*/ HashSet<T> hs, slice<T> other) {
    return hs.IsProperSupersetOfSet(NewHashSet<T>(other));
}

internal static bool IsProperSupersetOfSet⁔<T>(/*this*/ HashSet<T> hs, HashSet<T> other) {
    if (hs.IsEmpty()) {
        return false;
    }

    if (len(other) == 0) {
        return true;
    }

    if (len(other) >= len(hs)) {
        return false;
    }

    foreach (var (k, _) in other) {
        if (!hs.Contains(k)) {
            return false;
        }
    }

    return true;
}

} // end hashset_package
