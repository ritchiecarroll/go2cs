// limits.go - Gbtc
// Copyright © 2026 The go2cs Authors. All rights reserved.
//
// SPDX-License-Identifier: AGPL-3.0-only
// Use of this source code is governed by the GNU Affero General Public License
// version 3 only, which can be found in the LICENSE file.
// Additional permission for emitted output: see LICENSE-EXCEPTION (AGPL section 7).

//go:build linux

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

// The limits that bound the bill. A host such as Cloud Run bills an instance for the time in which it has at
// least one request, so that is what the day's limit counts: overlapping requests count once, a program that
// sleeps counts in full. Beside it: one visitor's share of an hour, what one visitor may do at the same time,
// and a short queue, because a request that waits is billed too.
//
// The day's sum is shared by all instances and outlives them, if there is a store for it (store.go). An instance
// adds what it worked before it lets anybody in, every few seconds while it works, and when it ends. Without an
// answer from the store it goes on for a few minutes of its own work, and then closes: a sum nobody can read is
// no limit. A visitor's share is counted by each instance for itself.
type limits struct {
	mu      sync.Mutex
	daily   time.Duration
	visitor time.Duration
	proxy   bool

	store  store
	day    string
	used   time.Duration // the day's work as far as this instance knows
	unsent time.Duration // what of it the store does not know yet
	alone  time.Duration // what was worked since the store last answered
	asked  time.Time
	active int
	since  time.Time
	adding sync.Mutex // held while the store is asked, never together with mu

	working  int
	visitors map[string]*share
}

type share struct {
	hour    time.Time
	used    time.Duration
	working int
}

const (
	maxWorking     = 8 // requests that run or wait on this instance
	maxPerVisitor  = 2
	askEvery       = 5 * time.Second
	maxAlone       = 5 * time.Minute
	maxLost        = 100 * time.Millisecond // work too short to send at once; it is sent with the next
	refusedDay     = "day"                  // the page explains these three
	refusedVisitor = "visitor"              // to the visitor
	refusedBusy    = "busy"
)

func newLimits(daily, visitor time.Duration, proxy bool, store store) *limits {
	return &limits{store: store, daily: daily, visitor: visitor, proxy: proxy, visitors: map[string]*share{}}
}

// roll adds the time since the last look to the day's sum. The caller holds mu.
func (l *limits) roll() {
	now := time.Now()
	if today := now.UTC().Format(time.DateOnly); today != l.day {
		l.day, l.used, l.unsent, l.asked = today, 0, 0, time.Time{}
	} else if l.active > 0 {
		worked := now.Sub(l.since)
		l.used += worked
		l.unsent += worked
		l.alone += worked
	}
	l.since = now
}

// started counts the time this server took to start, which the host bills as well.
func (l *limits) started(took time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	l.used += took
	l.unsent += took
}

// metered counts the time in which any request is open.
func (l *limits) metered(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		l.change(1)
		defer l.change(-1)
		next.ServeHTTP(w, r)
		// The host stops this server's processor once no request is open, so what is left to send goes now.
		l.mu.Lock()
		l.roll()
		last := l.active == 1 && l.unsent > maxLost
		l.mu.Unlock()
		if last {
			l.share(0)
		}
	})
}

func (l *limits) change(by int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	l.active += by
}

func (l *limits) open() bool {
	l.share(askEvery)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	return l.left()
}

// left says whether there is work left for today. The caller holds mu.
func (l *limits) left() bool {
	return l.used < l.daily && (l.store == nil || l.alone < maxAlone)
}

// share tells the store what this instance worked and learns the sum of all, unless it did so less than every ago.
func (l *limits) share(every time.Duration) {
	if l.store == nil {
		return
	}
	l.adding.Lock()
	defer l.adding.Unlock()
	l.mu.Lock()
	l.roll()
	if time.Since(l.asked) < every {
		l.mu.Unlock()
		return
	}
	day, sending := l.day, l.unsent.Truncate(time.Millisecond)
	l.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	sum, err := l.store.add(ctx, day, sending)

	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	if l.day != day {
		return
	}
	l.asked = time.Now()
	if err == nil && sum < sending {
		err = fmt.Errorf("the store's sum %v is less than what was just added, %v", sum, sending)
	}
	if err != nil {
		log.Printf("the day's sum is not shared: %v", err)
		return
	}
	l.unsent -= sending
	l.used = sum + l.unsent
	l.alone = 0
}

// keepSharing shares while requests are open, for as long as the server runs.
func (l *limits) keepSharing() {
	for range time.Tick(askEvery) {
		l.mu.Lock()
		busy := l.active > 0
		l.mu.Unlock()
		if busy {
			l.share(askEvery)
		}
	}
}

// enter lets a request that needs work in, or says why not. The caller calls leave when the work is done.
func (l *limits) enter(r *http.Request) (leave func(), refusal string) {
	who := l.address(r)
	l.share(askEvery)
	l.mu.Lock()
	defer l.mu.Unlock()
	l.roll()
	now := time.Now()
	for address, s := range l.visitors {
		if s.working == 0 && now.Sub(s.hour) > time.Hour {
			delete(l.visitors, address)
		}
	}
	s := l.visitors[who]
	if s == nil {
		s = &share{hour: now}
		l.visitors[who] = s
	}
	switch {
	case !l.left():
		return nil, refusedDay
	case s.used >= l.visitor:
		return nil, refusedVisitor
	case s.working >= maxPerVisitor || l.working >= maxWorking:
		return nil, refusedBusy
	}
	l.working++
	s.working++
	return func() {
		l.mu.Lock()
		defer l.mu.Unlock()
		l.working--
		s.working--
		s.used += time.Since(now)
	}, ""
}

// address is the visitor's network: an IPv6 visitor has a whole /64 to choose addresses from.
func (l *limits) address(r *http.Request) string {
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	if l.proxy {
		// The host appends the address it saw. What stands before it came from the visitor and may be made up.
		all := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
		host = strings.TrimSpace(all[len(all)-1])
	}
	ip := net.ParseIP(host)
	if ip == nil {
		return "unknown"
	}
	if ip.To4() == nil {
		ip = ip.Mask(net.CIDRMask(64, 128))
	}
	return ip.String()
}
