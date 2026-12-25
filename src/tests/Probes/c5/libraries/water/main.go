package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/ThreeDotsLabs/watermill"
	"github.com/ThreeDotsLabs/watermill/components/cqrs"
	"github.com/ThreeDotsLabs/watermill/message"
	"github.com/ThreeDotsLabs/watermill/message/router/middleware"
	"github.com/ThreeDotsLabs/watermill/pubsub/gochannel"
	"github.com/go-co-op/gocron/v2"
	"github.com/google/uuid"
	cache "github.com/jellydator/ttlcache/v3"
	"github.com/jonboulle/clockwork"
	"github.com/olebedev/emitter"
)

type Booked struct {
	Room string
	N    int
}

func main() {
	log := watermill.NopLogger{}
	ps := gochannel.NewGoChannel(gochannel.Config{OutputChannelBuffer: 10, Persistent: true}, log)
	router, err := message.NewRouter(message.RouterConfig{}, log)
	fmt.Println(err)
	router.AddMiddleware(middleware.CorrelationID, middleware.Retry{MaxRetries: 3, InitialInterval: time.Millisecond}.Middleware, middleware.Recoverer)
	var fails atomic.Int32
	router.AddHandler("up", "in", ps, "out", ps, func(m *message.Message) ([]*message.Message, error) {
		if string(m.Payload) == "b" && fails.Add(1) < 3 {
			if fails.Load() == 1 {
				panic("first")
			}
			return nil, errors.New("retry me")
		}
		o := message.NewMessage(watermill.NewUUID(), []byte(strings.ToUpper(string(m.Payload))))
		o.Metadata.Set("from", m.Metadata.Get("k"))
		return message.Messages{o}, nil
	})
	var mu sync.Mutex
	var got []string
	done := make(chan struct{})
	router.AddNoPublisherHandler("sink", "out", ps, func(m *message.Message) error {
		mu.Lock()
		defer mu.Unlock()
		got = append(got, fmt.Sprint(string(m.Payload), m.Metadata.Get("from"), middleware.MessageCorrelationID(m)))
		if len(got) == 3 {
			close(done)
		}
		return nil
	})
	bus, err := cqrs.NewEventBusWithConfig(ps, cqrs.EventBusConfig{GeneratePublishTopic: func(p cqrs.GenerateEventPublishTopicParams) (string, error) { return "ev." + p.EventName, nil }, Marshaler: cqrs.JSONMarshaler{GenerateName: cqrs.StructName}})
	fmt.Println(err)
	proc, err := cqrs.NewEventProcessorWithConfig(router, cqrs.EventProcessorConfig{GenerateSubscribeTopic: func(p cqrs.EventProcessorGenerateSubscribeTopicParams) (string, error) {
		return "ev." + p.EventName, nil
	}, SubscriberConstructor: func(cqrs.EventProcessorSubscriberConstructorParams) (message.Subscriber, error) { return ps, nil }, Marshaler: cqrs.JSONMarshaler{GenerateName: cqrs.StructName}})
	fmt.Println(err)
	ev := make(chan *Booked, 1)
	fmt.Println(proc.AddHandlers(cqrs.NewEventHandler("onBooked", func(ctx context.Context, e *Booked) error { ev <- e; return nil })))
	go router.Run(context.Background())
	<-router.Running()
	for i, s := range []string{"a", "b", "c"} {
		m := message.NewMessage(fmt.Sprint(i), []byte(s))
		m.Metadata.Set("k", fmt.Sprint(i))
		middleware.SetCorrelationID("cor"+s, m)
		ps.Publish("in", m)
	}
	<-done
	sort.Strings(got)
	fmt.Println(got, fails.Load())
	fmt.Println(bus.Publish(context.Background(), &Booked{"101", 2}), *<-ev, router.Close())

	clock := clockwork.NewFakeClockAt(time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC))
	s, err := gocron.NewScheduler(gocron.WithClock(clock), gocron.WithLocation(time.UTC))
	fmt.Println(err)
	runs := make(chan string, 20)
	j, err := s.NewJob(gocron.DurationJob(time.Hour), gocron.NewTask(func(a string, b int) { runs <- fmt.Sprint(a, b) }, "x", 1), gocron.WithName("hourly"), gocron.WithTags("t"), gocron.WithEventListeners(gocron.AfterJobRuns(func(id uuid.UUID, name string) { runs <- "after " + name })))
	fmt.Println(j.Name(), j.Tags(), err)
	c, err := s.NewJob(gocron.CronJob("30 6 * * 1-5", false), gocron.NewTask(func() {}))
	fmt.Println(err)
	d, err := s.NewJob(gocron.WeeklyJob(1, gocron.NewWeekdays(time.Friday), gocron.NewAtTimes(gocron.NewAtTime(9, 15, 0))), gocron.NewTask(func() {}))
	fmt.Println(err)
	s.Start()
	for _, x := range []gocron.Job{j, c, d} {
		n, err := x.NextRun()
		fmt.Println(n, err)
	}
	nr, err := c.NextRuns(3)
	fmt.Println(nr, err)
	clock.BlockUntil(3)
	clock.Advance(time.Hour)
	fmt.Println(<-runs, <-runs)
	_, err = s.NewJob(gocron.CronJob("bad", false), gocron.NewTask(func() {}))
	fmt.Println(err)
	_, err = s.NewJob(gocron.DurationJob(time.Second), gocron.NewTask(func(int) {}, "str"))
	fmt.Println(err)
	fmt.Println(len(s.Jobs()), s.RemoveJob(j.ID()), len(s.Jobs()), s.Shutdown())

	em := &emitter.Emitter{}
	ch := em.On("user.*", emitter.Sync)
	go em.Emit("user.new", 42, "s")
	e := <-ch
	fmt.Println(e.OriginalTopic, e.Int(0), e.String(1), em.Topics())
	tc := cache.New(cache.WithTTL[string, int](40*time.Millisecond), cache.WithCapacity[string, int](2), cache.WithDisableTouchOnHit[string, int]())
	ec := make(chan string, 5)
	tc.OnEviction(func(_ context.Context, r cache.EvictionReason, i *cache.Item[string, int]) {
		ec <- fmt.Sprint(r, i.Key())
	})
	tc.Set("a", 1, cache.DefaultTTL)
	tc.Set("b", 2, cache.NoTTL)
	tc.Set("c", 3, cache.DefaultTTL)
	fmt.Println(tc.Get("a") == nil, tc.Get("c").Value(), <-ec)
	go tc.Start()
	fmt.Println(<-ec, tc.Len(), tc.Has("b"))
	tc.Stop()
}
