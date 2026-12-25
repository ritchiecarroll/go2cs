package main

import (
	"errors"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"text/tabwriter"
)

type Money int64

func (m Money) String() string {
	sign := ""
	if m < 0 {
		sign, m = "-", -m
	}
	return fmt.Sprintf("%s$%d.%02d", sign, int64(m)/100, int64(m)%100)
}

type Account struct {
	ID      string
	Balance Money
	history []entry
}

type entry struct {
	kind   string
	amount Money
	after  Money
}

type InsufficientError struct {
	Need, Have Money
}

func (e *InsufficientError) Error() string {
	return fmt.Sprintf("need %v, have %v", e.Need, e.Have)
}

var ErrNoAccount = errors.New("no such account")

type Bank struct {
	mu       sync.Mutex
	accounts map[string]*Account
	audit    func(format string, args ...any)
}

func (b *Bank) with(id string, f func(*Account) error) (err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	defer func() {
		if err != nil {
			err = fmt.Errorf("account %s: %w", id, err)
			b.audit("failed %s: %v\n", id, err)
		}
	}()
	a, ok := b.accounts[id]
	if !ok {
		return ErrNoAccount
	}
	return f(a)
}

func (b *Bank) Deposit(id string, m Money) error {
	return b.with(id, func(a *Account) error {
		a.Balance += m
		a.history = append(a.history, entry{"deposit", m, a.Balance})
		return nil
	})
}

func (b *Bank) Withdraw(id string, m Money) error {
	return b.with(id, func(a *Account) error {
		if a.Balance < m {
			return &InsufficientError{m, a.Balance}
		}
		a.Balance -= m
		a.history = append(a.history, entry{kind: "withdraw", amount: m, after: a.Balance})
		return nil
	})
}

func (b *Bank) Transfer(from, to string, m Money) (err error) {
	if err = b.Withdraw(from, m); err != nil {
		return
	}
	if err := b.Deposit(to, m); err != nil {
		if e2 := b.Deposit(from, m); e2 != nil {
			return errors.Join(err, e2)
		}
		return fmt.Errorf("rolled back: %w", err)
	}
	return nil
}

func main() {
	var log strings.Builder
	b := &Bank{accounts: map[string]*Account{"ann": {ID: "ann"}, "bob": {ID: "bob", Balance: 1050}}}
	b.audit = func(f string, args ...any) { fmt.Fprintf(&log, f, args...) }
	var wg sync.WaitGroup
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := b.Deposit("ann", Money(i)); err != nil {
				panic(err)
			}
		}()
	}
	wg.Wait()
	fmt.Println(b.Transfer("ann", "bob", 2000))
	err := b.Transfer("bob", "ann", 999999)
	var ins *InsufficientError
	fmt.Println(err, errors.As(err, &ins), ins)
	err = b.Transfer("bob", "carl", 5)
	fmt.Println(err, errors.Is(err, ErrNoAccount))
	ids := make([]string, 0, len(b.accounts))
	for id := range b.accounts {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	tw := tabwriter.NewWriter(os.Stdout, 0, 8, 2, ' ', tabwriter.AlignRight|tabwriter.Debug)
	for _, id := range ids {
		a := b.accounts[id]
		last := a.history[len(a.history)-1]
		fmt.Fprintf(tw, "%s\t%v\t%d\t%+v\t\n", id, a.Balance, len(a.history), last)
	}
	tw.Flush()
	fmt.Print(log.String())
	fmt.Println(Money(-5), Money(-12345))
}
