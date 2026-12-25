package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"text/template"
	"time"
)

type Item struct {
	Name  string        `json:"name"`
	Tags  []string      `json:"tags,omitempty"`
	Price float64       `json:"price"`
	Wait  time.Duration `json:"wait"`
}

type opens []func() (func() int, error)

var errStock = errors.New("out of stock")

func find(items []Item, name string) (Item, error) {
	i := slices.IndexFunc(items, func(it Item) bool { return it.Name == name })
	if i < 0 {
		return Item{}, fmt.Errorf("find %q: %w", name, errStock)
	}
	return items[i], nil
}

func guarded(f func()) (msg string) {
	defer func() {
		if r := recover(); r != nil {
			msg = fmt.Sprint("recovered: ", r)
		}
	}()
	f()
	return "no panic"
}

func main() {
	items := []Item{{"pear", []string{"fruit", "green"}, 1.25, 1500 * time.Millisecond}, {"apple", nil, 0.5, 0}, {"kiwi", []string{"fruit"}, 0.75, time.Minute}}
	slices.SortFunc(items, func(a, b Item) int { return strings.Compare(a.Name, b.Name) })
	b, err := json.MarshalIndent(items, "", "  ")
	fmt.Println(string(b), err)

	var back []Item
	fmt.Println(json.Unmarshal(b, &back), len(back), back[2].Wait)

	_, err = find(items, "plum")
	fmt.Println(err, errors.Is(err, errStock))

	var wg sync.WaitGroup
	var mu sync.Mutex
	sum, ch := 0, make(chan int, 4)
	for i := range 8 {
		wg.Go(func() { ch <- i * i })
	}
	go func() { wg.Wait(); close(ch) }()
	for v := range ch {
		mu.Lock()
		sum += v
		mu.Unlock()
	}
	fmt.Println("sum", sum)

	var o opens
	for i := range 3 {
		o = append(o, func() (func() int, error) { return func() int { return i * 10 }, nil })
	}
	for _, open := range o {
		f, err := open()
		fmt.Print(f(), " ", err, "; ")
	}
	fmt.Println()

	var none []int
	fmt.Println(guarded(func() { fmt.Println(none[len(items)]) }))
	t := template.Must(template.New("t").Parse("{{range .}}{{.Name}}={{printf \"%.2f\" .Price}} {{end}}\n"))
	if err := t.Execute(os.Stdout, items); err != nil {
		fmt.Println(err)
	}
	fmt.Println(time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC).Format(time.RFC1123), time.Unix(0, 0).UTC())
	os.Exit(3)
}
