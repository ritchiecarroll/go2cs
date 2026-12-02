namespace go;

using fmt = fmt_package;
using sort = sort_package;

partial class main_package {

public partial struct @void {
}

partial struct Set<T> /*map[T, @void]*/;

partial struct Bag<T> /*map[T, EmptyStruct]*/;

partial struct Index<K, V> /*map[K, V]*/;

partial struct Pipe<T> /*chan T*/;

partial struct Stack<T> /*[]T*/;

public static Set<T> NewSet<T>(params variadic<T> itemsʗp) {
    var items = itemsʗp.sslice();

    var s = new Set<T>(len(items));

    foreach (var (_, item) in range(items)) {
        s.Add(item);
    }

    return s;
}

public static bool Add<T>(this Set<T> s, T item) {
    item = item.ΔCopy();

    var (_, ok) = s[item, ꟷ]; if (ok) {
        return false;
    }

    s[item] = new @void();
    return true;
}

public static bool Has<T>(this Set<T> s, T item) {
    var (_, ok) = s[item, ꟷ];
    return ok;
}

public static void Reset<T>(this ref Set<T> s) {
    s = new Set<T>(0);
}

public static void Put<T>(this Bag<T> b, T item) {
    item = item.ΔCopy();

    b[item] = new EmptyStruct();
}

public static void Drop<T>(this ref Bag<T> b, T item) {
    item = item.ΔCopy();

    delete(b, item);
}

public static (V, bool) Get<K, V>(this Index<K, V> ix, K key) {
    var (value, ok) = ix[key, builtin.GoZero<V>, ꟷ];
    return (value.ΔCopy(), ok);
}

public static void Put<K, V>(this ref Index<K, V> ix, K key, V value) {
    key = key.ΔCopy();
    value = value.ΔCopy();

    if (ix == nil) {
        ix = new Index<K, V>(0);
    }

    (ix)[key] = value.ΔCopy();
}

public static void Send<T>(this Pipe<T> p, T value) {
    value = value.ΔCopy();

    p.ᐸꟷ(value.ΔCopy());
}

public static slice<T> Drain<T>(this ref Pipe<T> p) {
    close<T>(p);

    slice<T> @out = default;

    foreach (var value in p) {
        @out = append(@out, value.ΔCopy());
    }

    return @out;
}

public static void Push<T>(this ref Stack<T> s, T value) {
    s = append(s, value.ΔCopy());
}

public static T Peek<T>(this Stack<T> s) {
    return s[len(s) - 1].ΔCopy();
}

public static slice<T> Keys<T>(this Set<T> s) {
    var keys = new slice<T>(0, len(s));

    foreach (var (key, _) in s) {
        keys = append(keys, key.ΔCopy());
    }

    return keys;
}

public static slice<T> Keys<T>(this Bag<T> b) {
    var keys = new slice<T>(0, len(b));

    foreach (var (key, _) in b) {
        keys = append(keys, key.ΔCopy());
    }

    return keys;
}

public static slice<K> Keys<K, V>(this Index<K, V> ix) {
    var keys = new slice<K>(0, len(ix));

    foreach (var (key, _) in ix) {
        keys = append(keys, key.ΔCopy());
    }

    return keys;
}

internal static slice<nint> sortedInts(slice<nint> values) {
    sort.Ints(values);
    return values;
}

internal static slice<@string> sortedStrings(slice<@string> values) {
    sort.Strings(values);
    return values;
}

// Hoisted @string literals (single allocation; Go keeps these in RODATA)
private static readonly @string twoˢ = "two"u8;

internal static void main() {
    var ints = NewSet<nint>(3, 1, 2, 3);
    fmt.Println("Set[int]:", len(ints), ints.Has(2), ints.Has(9), ints.Add(4), ints.Add(4), sortedInts(ints.Keys()));
    ints.Reset();
    fmt.Println("Set[int] after Reset:", len(ints), ints == nil);

    var words = NewSet<@string>((@string)"go", (@string)"cs");
    fmt.Println("Set[string]:", len(words), words.Has((@string)"go"), sortedStrings(words.Keys()));

    var bag = new Bag<nint>(2);
    bag.Put(7);
    bag.Put(8);
    bag.Drop(7);
    fmt.Println("Bag[int]:", len(bag), sortedInts(bag.Keys()));

    Bag<@string> names = new Bag<@string>(new map<@string, EmptyStruct>{["a"] = new()});
    names.Put((@string)"b");
    fmt.Println("Bag[string]:", sortedStrings(names.Keys()));

    Index<@string, nint> ages = default;
    ages.Put((@string)"x", 1);
    ages.Put((@string)"y", 2);
    var (age, ok) = ages.Get((@string)"y");
    var (_, missing) = ages.Get((@string)"z");
    fmt.Println("Index[string, int]:", age, ok, missing, sortedStrings(ages.Keys()));

    var labels = new Index<nint, @string>(new map<nint, @string>{[1] = "one"});
    labels.Put(2, twoˢ);
    var (label, _) = labels.Get(2);
    fmt.Println("Index[int, string]:", label, sortedInts(labels.Keys()));

    var pipe = new Pipe<nint>(3);
    pipe.Send(1);
    pipe.Send(2);
    fmt.Println("Pipe[int]:", cap(pipe), len(pipe), pipe.Drain());

    var texts = new Pipe<@string>(1);
    texts.Send((@string)"hi");
    fmt.Println("Pipe[string]:", texts.Drain());

    var stack = new Stack<nint>(0, 4);
    stack.Push(5);
    stack.Push(6);
    fmt.Println("Stack[int]:", len(stack), cap(stack), stack.Peek());

    Stack<@string> tags = default;
    tags.Push((@string)"t");
    fmt.Println("Stack[string]:", tags.Peek(), len(tags));
}

} // end main_package
