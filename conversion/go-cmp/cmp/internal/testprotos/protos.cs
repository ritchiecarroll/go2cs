// Copyright 2017, The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

namespace go.github.com.google.go_cmp.cmp.@internal;

partial class testprotos_package {

public static partial bool Equal(Message x, Message y) {
    if (x == nil || y == nil) {
        return x == nil && y == nil;
    }
    return x.String() == y.String();
}

partial interface Message {
    void Proto();
    @string String();
}

partial interface proto {
    void Proto();
}

partial struct notComparable {
    internal Action unexportedField;
}

partial struct Stringer {
    public @string X;
}

internal static @string String⁔(/*this*/ ref Stringer s) { return s.X; }

partial struct Eagle_States /*num:nint*/;

partial struct Eagle_MissingCalls /*num:nint*/;

partial struct Dreamer_States /*num:nint*/;

partial struct Dreamer_MissingCalls /*num:nint*/;

partial struct Slap_States /*num:nint*/;

partial struct Goat_States /*num:nint*/;

partial struct Donkey_States /*num:nint*/;

partial struct SummerType /*num:nint*/;

partial struct Eagle {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Dreamer {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Slap {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Goat {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Donkey {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Germ {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Dish {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Dirt {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Wizard {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Sadistic {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct HoneyStatus /*num:nint*/;

partial struct PoisonType /*num:nint*/;

partial struct MetaData {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

partial struct Restrictions {
    /*embed*/ internal proto proto;
    /*embed*/ internal notComparable notComparable;
    /*embed*/ public Stringer Stringer;
}

} // end testprotos_package
