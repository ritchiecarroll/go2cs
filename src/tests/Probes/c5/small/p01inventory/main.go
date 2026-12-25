package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
)

type Category string

const (
	Tools Category = "tools"
	Toys  Category = "toys"
)

type Item struct {
	SKU      string
	Name     string
	Cat      Category
	Qty      int
	Price    float64
	Supplier *Supplier
}
type Supplier struct {
	Name  string
	Phone string
}
type Inventory struct {
	items   map[string]*Item
	history []Event
	byCat   map[Category]map[string]*Item
	low     func(*Item) bool
}
type Event struct {
	Kind string
	SKU  string
	N    int
}
type StockError struct {
	SKU        string
	Have, Want int
}

func (e StockError) Error() string {
	return fmt.Sprintf("%s: have %d, want %d", e.SKU, e.Have, e.Want)
}

var ErrUnknown = errors.New("unknown sku")

func NewInventory() *Inventory {
	return &Inventory{
		items: make(map[string]*Item),
		byCat: map[Category]map[string]*Item{},
		low:   func(i *Item) bool { return i.Qty < 5 },
	}
}

func (inv *Inventory) Add(it Item) *Inventory {
	if old, ok := inv.items[it.SKU]; ok {
		old.Qty += it.Qty
		inv.history = append(inv.history, Event{"restock", it.SKU, it.Qty})
		return inv
	}
	inv.items[it.SKU] = &it
	if _, ok := inv.byCat[it.Cat]; !ok {
		inv.byCat[it.Cat] = map[string]*Item{}
	}
	inv.byCat[it.Cat][it.SKU] = &it
	inv.history = append(inv.history, Event{Kind: "add", SKU: it.SKU, N: it.Qty})
	return inv
}

func (inv *Inventory) Remove(sku string, n int) (rem int, err error) {
	it, ok := inv.items[sku]
	switch {
	case !ok:
		return 0, fmt.Errorf("remove %q: %w", sku, ErrUnknown)
	case it.Qty < n:
		return it.Qty, &StockError{sku, it.Qty, n}
	}
	it.Qty -= n
	defer func(before int) {
		inv.history = append(inv.history, Event{"remove", sku, before - it.Qty})
	}(it.Qty + n)
	return it.Qty, nil
}

func (inv Inventory) Total() (total float64) {
	for _, it := range inv.items {
		total += float64(it.Qty) * it.Price
	}
	return
}

func (inv *Inventory) Sorted(less func(a, b *Item) bool) []*Item {
	out := make([]*Item, 0, len(inv.items))
	for _, it := range inv.items {
		out = append(out, it)
	}
	sort.Slice(out, func(i, j int) bool { return less(out[i], out[j]) })
	return out
}

func main() {
	acme := &Supplier{"Acme", "555"}
	inv := NewInventory()
	inv.Add(Item{"h1", "Hammer", Tools, 10, 12.5, acme}).
		Add(Item{SKU: "t1", Name: "Robot", Cat: Toys, Qty: 3, Price: 19.99}).
		Add(Item{SKU: "h1", Qty: 2})
	inv.byCat[Tools]["h1"].Price *= 1.1
	inv.byCat[Tools]["h1"].Supplier.Phone += "-1"
	fmt.Println(acme.Phone, inv.items["h1"].Qty, inv.items["h1"] == inv.byCat["tools"]["h1"])
	for _, c := range []struct {
		sku string
		n   int
	}{{"h1", 4}, {"t1", 5}, {"zz", 1}} {
		rem, err := inv.Remove(c.sku, c.n)
		var se *StockError
		switch {
		case errors.Is(err, ErrUnknown):
			fmt.Println("unknown:", err)
		case errors.As(err, &se):
			fmt.Println("short:", se, se.Want-se.Have, rem)
		case err == nil:
			fmt.Println("ok", rem)
		}
	}
	for _, it := range inv.Sorted(func(a, b *Item) bool { return a.Name < b.Name }) {
		sup := "-"
		if it.Supplier != nil {
			sup = it.Supplier.Name
		}
		fmt.Printf("%-10s|%-6v|%3d|%8.2f|%s|%t\n", it.Name, it.Cat, it.Qty, it.Price, sup, inv.low(it))
	}
	fmt.Printf("%.2f %+v\n", inv.Total(), inv.history)
	fmt.Println(strings.ToUpper(string(Tools)), Tools+"!", len(Toys), Tools < Toys)
	fmt.Printf("%v %+v\n", *inv.items["t1"], *inv.items["t1"])
	fmt.Fprintf(os.Stdout, "%s|%v|%q|%x\n", Tools, Tools, Toys, Toys)
}
