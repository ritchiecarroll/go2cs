// AwaitName uses `await`, an ordinary identifier in Go, for every kind of name inside functions that wait on a channel.
// C# reads the bare word as a keyword inside an async method, and a twin (GoTwinsFor) is one, so each use must be
// escaped. Run it with twins too: run-behavioral.ps1 --mn --filter AwaitName.
package main

import "fmt"

// A function, called plainly and started as a goroutine.
func await(c chan int) int {
	return <-c
}

type gate struct {
	await int
	c     chan int
}

// A method.
func (g *gate) Await() int { return g.await + <-g.c }

type waiter interface{ await(n int) int }

type door struct{ c chan int }

func (d door) await(n int) int { return n + <-d.c }

// A parameter and a named result.
func param(await chan int) int {
	v := <-await
	return v + len(await)
}

func result(c chan int) (await int, err error) {
	await = <-c
	await++
	return
}

// A local, captured by a closure that waits, and a function value.
func local(c chan int) int {
	await := 10
	f := func() int {
		await += <-c
		return await
	}
	return f() + await
}

// A label and a range variable.
func loop(c chan int) (sum int) {
await:
	for {
		select {
		case await, ok := <-c:
			if !ok {
				break await
			}
			sum += await
		}
	}
	for await := range 3 {
		sum += await
	}
	return sum
}

func send(c chan int, values ...int) {
	for _, v := range values {
		c <- v
	}
}

func relay(in, out chan int) {
	out <- await(in)
}

func main() {
	c := make(chan int)

	go send(c, 1)
	fmt.Println("function", await(c))

	out := make(chan int)
	go relay(c, out)
	go send(c, 2)
	fmt.Println("goroutine", await(out))

	f := await
	go send(c, 3)
	fmt.Println("value", f(c))

	g := &gate{await: 40, c: c}
	go send(c, 4)
	fmt.Println("field", g.Await(), g.await)

	var w waiter = door{c}
	go send(c, 5)
	fmt.Println("interface", w.await(50))

	go send(c, 6)
	fmt.Println("parameter", param(c))

	go send(c, 7)
	await, err := result(c)
	fmt.Println("result", await, err)

	go send(c, 8)
	fmt.Println("local", local(c))

	d := make(chan int)
	go func() {
		send(d, 1, 2, 3)
		close(d)
	}()
	fmt.Println("loop", loop(d))
}
