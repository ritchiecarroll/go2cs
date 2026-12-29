# r/golang: a message to the moderators, and facts to write from

> For the owner's review. **This page is not a post to paste.** r/golang's rules are said to ban AI-generated posts, comments and post
> targets, so a post there has to be the owner's own writing. Read the rules on Reddit first ([the plan](../PLAN-launch.md) says why).

## 1. The question to the moderators

To be put in the owner's own words. What it should say:

- who asks, and what for: go2cs, an open-source converter from Go to C#, started in 2018;
- the point for the subreddit: Go's own test suites, converted and run on .NET, as a check of how closely Go's semantics can be kept;
- openly: since June 2026 most of the new code was written with AI agents under the owner's direction, as
  [this page](https://go2cs.net/AIAssistance.html) says; the post itself is written by hand;
- the question: may it have a post of its own, does it belong in the weekly projects thread, or neither?

## 2. What to say to Go developers

Nobody there needs to leave Go, and the post should say so early. What is new to them is what it takes to keep Go's behavior on another
runtime.

**A possible title:** "What it takes to run Go's own test suites on .NET"

**The method, in one paragraph's worth of facts:**

- Each standard-library package's `_test.go` files are converted too, run, and compared with `go test`, test by test.
- Each difference that is known is listed by name, with its reason. [The table](https://go2cs.net/ValidatedTestPackages.html)
- It tracks Go 1.26.12. Go 1.27 is next.

**What was hard, and may interest them.** Pick two or three:

- Go takes an address for you: in `wg.Wait()` the C# has to show the hidden `&wg`. The example is
  [here](https://go2cs.net/Features.html#what-the-c-shows-that-go-does-for-you), and it went down well before.
- What moves to the heap, and what does not.
- `defer` takes its arguments at once, and a deferred function can change a named result.
- Slices that share an array, down to `cap()` after an `append`.
- Interfaces that a type satisfies without saying so, on a runtime where it has to say so.
- `unsafe` and `reflect`: two pointers to one element have to be equal, however each was made. This one still makes work.

**What does not match, to be said before others say it:**

- By default a goroutine is an operating-system thread. [Async twins](https://go2cs.net/AsyncTwins.html), an experimental option, run those that
  wait on a small pool.
- It is usually slower than Go, starts slowly and needs more memory. [Numbers](https://go2cs.net/Performance.html)
- Assembly does not convert, and cgo only in part. [Limits](https://go2cs.net/Limitations.html)
- It has been wrong in silence in places, and the releases of December fixed such cases.

**What runs:** Hugo, Caddy, etcd, TypeScript's compiler, client-go, SQLite. All compared with Go.

**A good last line:** which corner of Go's semantics would you expect this to get wrong?

## 3. Good to have at hand

- The Slack post of December 27 is the owner's own and can be the start of the text.
- The question that will come first there: *why?* The answer: for a .NET program that needs a library that exists only in Go. Whoever can
  use Go should.
