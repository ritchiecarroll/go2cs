# Draft: r/csharp

> For the owner's pass. About the language, not the packages: r/dotnet has the packages. It goes up a few days after r/dotnet,
> and it needs 1.26.12.4 on NuGet (the `foreach` example). Every C# sample here is the converter's own output.

## Title

Preferred:

    What Go looks like when you translate it to C#: 8 years of notes from writing a converter

Others:

    How do you write Go's defer, select and duck typing in C#? Here is what I ended up with
    I translate Go to C# for fun. These are the C# features that made it possible

## Text

What does `select` look like in C#? Or `defer`? Or a type that implements an interface without ever saying so?

I've been programming in C# for many years, and since 2018 I've spent my nights and weekends on [go2cs](https://go2cs.net), a converter that turns Go source code into C# that still reads like the Go it came from. I [posted about it here in 2020](LINK TO YOUR OLD r/csharp POST), when it was mostly ambition. Today Go's entire standard library runs as C# and is checked against Go's own tests.

Getting there taught me more about C# than about Go. A few favorites, all real output of the converter:

**Methods with a pointer receiver are `ref` extension methods.** In Go, `*Animal` can change the animal and `Animal` gets a copy. C# has both:

    // func (a *Animal) Rename(name string) { a.Name = name }
    public static void Rename(this ref Animal a, @string name) { a.Name = name; }

    // func (a Animal) Speak() string { return a.Name + " makes a sound" }
    public static @string Speak(this Animal a) { return a.Name + " makes a sound"u8; }

**Nobody implements an interface in Go. It just happens.** If `Dog` has a `Speak` method, it is a `Speaker`. In C#, the converter writes down the pair and a Roslyn source generator adds the missing implementation while you compile:

    Speaker s = d;

**`select` waits for several channels at once, and became a `switch` with `when`.** The pattern does the receive and hands you the value:

    switch (select(ᐸꟷ(resultsᴛ1, ꓸꓸꓸ), ᐸꟷ(selᴛ2, ꓸꓸꓸ))) {
    case 0 when resultsᴛ1.ꟷᐳ(out var r): {
        return r;
    }
    case 1 when selᴛ2.ꟷᐳ(out _): {
        return "too slow";
    }}

Yes, those arrows are valid C# names. They're letters that only look like Go's `<-`, so they stay out of the way of the names in your code.

**A Go iterator is a C# iterator.** This one is new, and it's my favorite, because it used to be the ugliest code of all:

    foreach (var n in genFib()) {
        if (n >= 10) {
            break;
        }
        fmt.Println(n);
    }

**And `defer` is the one I'm still not happy with.** A deferred call runs when the function ends, whatever happens, and it can even stop a panic and change the result. So every function with a `defer` gets a frame, an exception filter and a `finally`:

    internal static (nint result, error err) divide(nint a, nint b) {
        nint result = default; error err = default; GoFrame ᒐ = default;
        try {
            defer([GoFunc("divide.func1")] () => {
                var r = recover(); if (r != nil) {
                    err = fmt.Errorf("recovered: %v"u8, r);
                }
            }, ref ᒐ);

            (result, err) = (quo(a, b), default);
        }
        catch (Exception ᒐe) when (ᒐ.Is(ᒐe)) { ᒐ.Capture(); }
        finally { ᒐ.Run(); }
        return (result, err);
    }

It does exactly what Go does, but it's a lot of C# for one little word. **How would you have written it?** I'd honestly love a better idea.

You can play with all of this in your browser: https://play.go2cs.net. Write some Go on the left, read the C# on the right, and run both. The full list of how each Go construct maps to C# is in the [conversion strategies](https://go2cs.net/ConversionStrategies.html), and the code is [on GitHub](https://github.com/ritchiecarroll/go2cs).

Since June 2026 I've had [help from Claude](https://go2cs.net/AIAssistance.html), which now writes most of the code under my direction. Whether the result is right, Go's own tests decide.

Ritchie

---

### Notes on this draft (COORD, January 1)

1. **The samples are real.** One small Go program, converted tonight with the published 1.26.12.3, built and run beside Go. In the `defer` sample I only
   added line breaks; the converter puts the frame on the first and last line. The `foreach` sample is P4's converted Go by Example program and
   **needs 1.26.12.4**: before that is on NuGet and in the playground, this post must wait, or that part comes out.
2. **The open question about `defer` is the heart of it.** C# people like to improve code more than they like to admire it. If you don't want the
   suggestions, change the last sentence of that part.
3. **Your old r/csharp post:** put its link in, or take the sentence out. Don't edit the old post itself; after the r/golang one we know what
   that does.
4. Six links in all, on purpose: fewer for the spam filter.
5. C5 converts and runs the samples once more the day before.
6. Questions to have an answer for: "Why not `using` for `defer`?" `using` runs at the end of a block, `defer` at the end of the function, it can sit
   in a loop, and it can recover. "Why not async for goroutines?" Go code never says which call waits; [Async twins](https://go2cs.net/AsyncTwins.html) is
   the experiment that does it. "Why the strange letters?" See the sample: they stay out of the way of your own names.
7. **Two sentences are my guess at how you feel:** "taught me more about C# than about Go" and "the one I'm still not happy with". Make them true.
