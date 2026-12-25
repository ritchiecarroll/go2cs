// A bank with embedded types, interfaces, method values, sentinel and custom errors, defer order, and a report.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"text/tabwriter"
	"time"
)

type Currency string

const (
	USD Currency = "USD"
	EUR Currency = "EUR"
)

type Amount struct {
	Minor int64
	Currency
}

func (a Amount) String() string { return fmt.Sprintf("%.2f %s", float64(a.Minor)/100, a.Currency) }
func (a Amount) Add(b Amount) (Amount, error) {
	if a.Currency != b.Currency {
		return a, &CurrencyError{a.Currency, b.Currency}
	}
	a.Minor += b.Minor
	return a, nil
}

type CurrencyError struct{ Want, Got Currency }

func (e *CurrencyError) Error() string {
	return "currency mismatch: want " + string(e.Want) + ", got " + string(e.Got)
}
func (e *CurrencyError) Is(target error) bool { return target == ErrInvalid }

var (
	ErrInvalid = errors.New("invalid operation")
	ErrFunds   = fmt.Errorf("%w: insufficient funds", ErrInvalid)
	nextID     atomic.Int64
	epoch      = time.Date(2024, time.February, 28, 22, 30, 0, 0, time.UTC)
)

type Kind uint8

const (
	Deposit Kind = iota + 1
	Withdraw
	Transfer
	numKinds = iota
)

func (k Kind) MarshalText() ([]byte, error) {
	names := [...]string{Deposit: "deposit", Withdraw: "withdraw", Transfer: "transfer"}
	if int(k) >= len(names) || k == 0 {
		return nil, fmt.Errorf("kind %d", k)
	}
	return []byte(names[k]), nil
}

type Entry struct {
	Kind   Kind      `json:"kind"`
	Amount Amount    `json:"amount"`
	At     time.Time `json:"at"`
	Note   string    `json:"note,omitempty"`
	peer   *base
}
type Clock func() time.Time
type Logger interface {
	Log(format string, args ...any)
}
type Holder interface {
	Balance() Amount
	ID() int64
}
type Account interface {
	Holder
	Deposit(Amount, ...string) error
	Withdraw(Amount) error
}
type base struct {
	mu      sync.Mutex
	id      int64
	owner   string
	balance Amount
	history []Entry
	Clock
	Logger
}

func (b *base) ID() int64       { return b.id }
func (b *base) Balance() Amount { b.mu.Lock(); defer b.mu.Unlock(); return b.balance }
func (b *base) apply(k Kind, a Amount, note string) (err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	defer func(before Amount) {
		if err != nil {
			b.balance = before
			err = fmt.Errorf("account %d: %w", b.id, err)
			return
		}
		b.history = append(b.history, Entry{Kind: k, Amount: a, At: b.Clock(), Note: note})
		b.Log("%s %v -> %v", b.owner, a, b.balance)
	}(b.balance)
	if b.balance, err = b.balance.Add(a); err == nil && b.balance.Minor < 0 {
		err = ErrFunds
	}
	return
}
func (b *base) Deposit(a Amount, notes ...string) error {
	if a.Minor <= 0 {
		return ErrInvalid
	}
	return b.apply(Deposit, a, strings.Join(notes, "/"))
}
func (b *base) Withdraw(a Amount) error {
	a.Minor = -a.Minor
	return b.apply(Withdraw, a, "")
}

type Savings struct {
	*base
	RateBP int
}

func (s Savings) Accrue() error {
	return s.apply(Deposit, Amount{s.balance.Minor * int64(s.RateBP) / 10000, s.balance.Currency}, "interest")
}

type Checking struct {
	base
	Overdraft int64
}

func (c *Checking) Withdraw(a Amount) error {
	err := c.base.Withdraw(a)
	if errors.Is(err, ErrFunds) && a.Minor-c.balance.Minor <= c.Overdraft {
		c.Log("overdraft for %s", c.owner)
		c.balance.Minor -= a.Minor
		return nil
	}
	return err
}

type memLog struct {
	sync.Mutex
	lines []string
}

func (m *memLog) Log(f string, a ...any) {
	m.Lock()
	defer m.Unlock()
	m.lines = append(m.lines, fmt.Sprintf(f, a...))
}

type Bank struct {
	accounts map[int64]Account
	log      *memLog
	now      time.Time
}

func (b *Bank) tick() time.Time { b.now = b.now.Add(45 * time.Minute); return b.now }
func (b *Bank) open(owner string, c Currency) base {
	return base{id: nextID.Add(1), owner: owner, balance: Amount{Currency: c}, Clock: b.tick, Logger: b.log}
}
func (b *Bank) Transfer(from, to int64, a Amount) (err error) {
	src, ok1 := b.accounts[from]
	dst, ok2 := b.accounts[to]
	if !ok1 || !ok2 {
		return fmt.Errorf("transfer %d->%d: %w", from, to, os.ErrNotExist)
	}
	if err = src.Withdraw(a); err != nil {
		return
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, src.Deposit(a, "refund"))
		}
	}()
	return dst.Deposit(a, "from", fmt.Sprint(from))
}
func total(hs ...Holder) (m map[Currency]Amount) {
	m = make(map[Currency]Amount)
	for _, h := range hs {
		b := h.Balance()
		m[b.Currency], _ = Amount{m[b.Currency].Minor, b.Currency}.Add(b)
	}
	return
}
func retry(ctx context.Context, n int, op func(int) error) (tries int, err error) {
	for tries = 1; tries <= n; tries++ {
		if err = op(tries); err == nil {
			return
		}
		select {
		case <-ctx.Done():
			return tries, context.Cause(ctx)
		default:
		}
	}
	return n, err
}

func main() {
	bank := &Bank{accounts: map[int64]Account{}, log: new(memLog), now: epoch}
	ann := &Checking{base{}, 5000}
	{
		o := bank.open("ann", USD)
		ann.id, ann.owner, ann.balance, ann.Clock, ann.Logger = o.id, o.owner, o.balance, o.Clock, o.Logger
	}
	sb := &base{id: nextID.Add(1), owner: "bob", balance: Amount{0, USD}, Clock: bank.tick, Logger: bank.log}
	bob := Savings{sb, 250}
	eve := &base{id: nextID.Add(1), owner: "eve", balance: Amount{Currency: EUR}, Clock: bank.tick, Logger: bank.log}
	for _, a := range []Account{ann, bob, eve} {
		bank.accounts[a.ID()] = a
	}
	steps := []struct {
		name string
		f    func() error
	}{
		{"dep", func() error { return ann.Deposit(Amount{10000, USD}, "pay", "day") }},
		{"zero", func() error { return ann.Deposit(Amount{}) }},
		{"xfer", func() error { return bank.Transfer(1, 2, Amount{2500, USD}) }},
		{"accrue", bob.Accrue},
		{"over", func() error { return ann.Withdraw(Amount{9000, USD}) }},
		{"over2", func() error { return ann.Withdraw(Amount{9000, USD}) }},
		{"cur", func() error { return bank.Transfer(2, 3, Amount{100, USD}) }},
		{"none", func() error { return bank.Transfer(9, 3, Amount{1, USD}) }},
	}
	for _, s := range steps {
		err := s.f()
		var ce *CurrencyError
		fmt.Printf("%-6s %v | %t %t %t\n", s.name, err, errors.Is(err, ErrInvalid), errors.As(err, &ce), errors.Is(err, os.ErrNotExist))
	}
	fmt.Println(total(ann, bob, eve), ann.Overdraft, bob.balance == Amount{2562, "USD"}, numKinds)
	fmt.Println(strings.Join(bank.log.lines, "\n"))
	js, err := json.MarshalIndent(ann.history, "", " ")
	fmt.Println(string(js), err)
	_, err = json.Marshal(Entry{Kind: 9})
	fmt.Println(err)
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, '.', tabwriter.AlignRight|tabwriter.Debug)
	ids := []int64{}
	for id := range bank.accounts {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, func(a, b int64) int { return int(b - a) })
	for _, id := range ids {
		var owner string
		switch a := bank.accounts[id].(type) {
		case *Checking:
			owner = a.owner + "*"
		case Savings:
			owner = a.owner + fmt.Sprint(a.RateBP)
		case *base:
			owner = a.owner
		}
		fmt.Fprintf(tw, "%d\t%s\t%v\t\n", id, owner, bank.accounts[id].Balance())
	}
	tw.Flush()
	var wg sync.WaitGroup
	for i := 1; i <= 50; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); _ = eve.Deposit(Amount{int64(i), EUR}) }()
	}
	wg.Wait()
	fmt.Println(eve.Balance(), len(eve.history), eve.history[49].At.Format(time.RFC1123), eve.history[0].At.Sub(epoch)%time.Hour)
	ctx, cancel := context.WithCancelCause(context.Background())
	fmt.Println(retry(ctx, 5, func(i int) error {
		if i == 3 {
			cancel(errors.New("gave up"))
		}
		return errors.New("busy")
	}))
	dep, bal := (*base).Deposit, eve.Balance
	fmt.Println(dep(eve, Amount{5, EUR}), bal(), Holder.ID(ann), Account.Balance(bob))
}
