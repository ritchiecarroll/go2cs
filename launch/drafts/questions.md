# Five questions to expect on Reddit

Each answer has two sentences. Say them in your own words: r/golang is said to ban comments that an AI wrote. The numbers are from 1.26.12.2 on Linux with 4 cores (start and size, December 28) and from the published performance page (speed, Windows).

**1. "A small program takes half a second to start? Go takes a millisecond."**

True: a program of 30 lines starts in about 0.4 seconds once published, and in 0.2 seconds as a native executable, where Go takes about a millisecond. That suits a server, a library or a longer job, and not a tool that your shell calls at every prompt.

**2. "How big is a hello world?"**

Published, about 99 MB with the .NET runtime in it, and about 200 MB as a native executable, where Go's file has 2.4 MB. It carries the converted Go standard library as well as .NET, and making it smaller is on the roadmap.

**3. "So it is slower than Go. By how much?"**

Usually about two to three times slower at computing and up to about five times at matching strings, while maps and plain function calls are faster than Go's in the normal .NET build. If you need Go's own speed, build the Go code as a native library and call that; go2cs is for when you want managed code that you can read, debug and ship with the rest of your .NET application.

**4. "What happens to goroutines? Are they tasks, or threads?"**

By default each goroutine is an operating-system thread, so a few thousand are fine and a hundred thousand are not. An experimental mode that you turn on yourself, called async twins, runs goroutines that wait on a small pool of threads instead.

**5. "How do I know that it isn't quietly wrong?"**

Go's own tests for each standard-library package are converted too, run, and compared with Go test by test, and every known difference is listed by name. It has been quietly wrong all the same: the releases of December 26 and 28 fixed programs that ran without an error and gave another result than Go, so compare your program's output with Go's before you rely on it.

---

## Where to find more, if someone goes on asking

| Topic | Page |
|:--|:--|
| Did AI write this? (your own answer, and this will be asked) | https://go2cs.net/FAQ.html#did-ai-write-this |
| The license of the converted code | https://go2cs.net/FAQ.html#what-license-covers-the-code-go2cs-generates |
| Why not a native library? | https://go2cs.net/FAQ.html#why-not-call-go-through-a-native-library-instead |
| The measurements behind question 3 | https://go2cs.net/Performance.html |

**Two things a reader may try first and trip over:**

- **`fzf` builds and stops at every start.** Known issues has the way around it: two changed lines, and then it works with plain ASCII input.
- **A native executable takes patience and memory.** A small tool such as `gron` needs about 14 minutes and 13 GB of memory to compile. In a container with a memory limit the compiler can stop before that; Known issues has the setting that helps.
