package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/PuerkitoBio/goquery"
	"github.com/alicebob/miniredis/v2"
	"github.com/cenkalti/backoff/v4"
	"github.com/fatih/color"
	"github.com/fsnotify/fsnotify"
	"github.com/go-viper/mapstructure/v2"
	"github.com/google/go-cmp/cmp"
	"github.com/google/uuid"
	"github.com/hashicorp/go-multierror"
	lru "github.com/hashicorp/golang-lru/v2"
	jsoniter "github.com/json-iterator/go"
	"github.com/olekukonko/tablewriter"
	"github.com/patrickmn/go-cache"
	perrors "github.com/pkg/errors"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/redis/go-redis/v9"
	"github.com/robfig/cron/v3"
	"github.com/rs/zerolog"
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"github.com/sirupsen/logrus"
	"github.com/spf13/cast"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"github.com/vmihailenco/msgpack/v5"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"golang.org/x/sync/errgroup"
	"golang.org/x/time/rate"
	"gopkg.in/yaml.v3"
)

type item struct {
	Name  string            `json:"name" yaml:"name" toml:"name" msgpack:"n" mapstructure:"name"`
	Price decimal.Decimal   `json:"price" yaml:"-" toml:"-" msgpack:"-"`
	Attrs map[string]string `json:"attrs,omitempty" yaml:"attrs,omitempty" toml:"attrs" msgpack:"a"`
	Sizes []int             `json:"sizes" yaml:"sizes,flow" toml:"sizes" msgpack:"s"`
}

func config() {
	v := viper.New()
	v.SetConfigType("yaml")
	fmt.Println(v.ReadConfig(strings.NewReader("server:\n  port: 8080\n  hosts: [a, b]\n  wait: 3s\n")))
	v.SetDefault("server.name", "x")
	os.Setenv("APP_SERVER_PORT", "9090")
	v.SetEnvPrefix("app")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()
	var c struct {
		Server struct {
			Port  int
			Hosts []string
			Wait  time.Duration
			Name  string
		}
	}
	fmt.Println(v.Unmarshal(&c), c, v.GetInt("server.port"), v.AllKeys() != nil)

	var out bytes.Buffer
	root := &cobra.Command{Use: "app", SilenceUsage: true}
	root.SetOut(&out)
	root.SetErr(&out)
	var n int
	var names []string
	add := &cobra.Command{Use: "add <x>", Short: "adds", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		cmd.Println("add", args, n, names)
		return nil
	}}
	add.Flags().IntVarP(&n, "count", "c", 1, "how many")
	add.Flags().StringSliceVar(&names, "name", nil, "names")
	root.AddCommand(add)
	for _, args := range [][]string{{"add", "z", "-c", "3", "--name=a,b"}, {"add"}, {"help", "add"}, {"ad"}} {
		root.SetArgs(args)
		err := root.Execute()
		fmt.Print(out.String(), "err=", err, "\n")
		out.Reset()
	}
}

func encoders() {
	it := item{"cup", decimal.RequireFromString("12.50"), map[string]string{"b": "2", "a": "1"}, []int{1, 2}}
	b, err := jsoniter.ConfigCompatibleWithStandardLibrary.Marshal(it)
	fmt.Println(string(b), err)
	var back item
	fmt.Println(json.Unmarshal(b, &back), cmp.Equal(it, back), cmp.Diff(it.Attrs, map[string]string{"a": "1"}) != "")
	y, err := yaml.Marshal([]item{it})
	fmt.Print(string(y), err, "\n")
	var tb bytes.Buffer
	fmt.Println(toml.NewEncoder(&tb).Encode(it), tb.String())
	var ti item
	md, err := toml.Decode(tb.String(), &ti)
	fmt.Println(md.Keys(), err, ti.Sizes)
	m, err := msgpack.Marshal(it)
	fmt.Printf("%d %v\n", len(m), err)
	var mi item
	fmt.Println(msgpack.Unmarshal(m, &mi), mi.Name, mi.Attrs, mi.Sizes)
	var ms item
	fmt.Println(mapstructure.WeakDecode(map[string]any{"name": 12, "Sizes": []string{"4", "5"}}, &ms), ms.Name, ms.Sizes)
	fmt.Println(gjson.GetBytes(b, "sizes.#").Int(), gjson.GetBytes(b, "attrs.@keys"), gjson.Get(`{"a":[{"b":1},{"b":2}]}`, "a.#(b>1).b"))
	s, err := sjson.Set(string(b), "attrs.c", []int{3})
	fmt.Println(s, err)
	fmt.Println(cast.ToInt("42"), cast.ToStringSlice([]any{1, "b"}), cast.ToDuration("2m"))
	d := decimal.NewFromInt(10).DivRound(decimal.NewFromInt(3), 4)
	fmt.Println(d, d.Mul(it.Price).StringFixed(2), d.Cmp(it.Price))
}

func logs() {
	var b bytes.Buffer
	core := zapcore.NewCore(zapcore.NewJSONEncoder(zapcore.EncoderConfig{MessageKey: "m", LevelKey: "l", EncodeLevel: zapcore.LowercaseLevelEncoder, EncodeDuration: zapcore.StringDurationEncoder}), zapcore.AddSync(&b), zap.InfoLevel)
	z := zap.New(core).With(zap.String("svc", "x"))
	z.Info("hi", zap.Int("n", 1), zap.Duration("d", time.Second), zap.Error(errors.New("bad")), zap.Any("m", map[string]int{"a": 1}))
	z.Sugar().Warnw("w", "k", []string{"v"})
	z.Debug("no")
	zl := zerolog.New(&b).With().Str("a", "b").Logger()
	zl.Info().Int("n", 2).Dict("d", zerolog.Dict().Bool("t", true)).Msg("zl")
	zl.Err(perrors.Wrap(errors.New("inner"), "outer")).Send()
	l := logrus.New()
	l.SetOutput(&b)
	l.SetFormatter(&logrus.TextFormatter{DisableTimestamp: true, DisableColors: true})
	l.WithFields(logrus.Fields{"z": 1, "a": "two words"}).Warn("lr")
	l.SetFormatter(&logrus.JSONFormatter{DisableTimestamp: true})
	l.WithError(errors.New("e")).Error("lj")
	slog.New(slog.NewTextHandler(&b, &slog.HandlerOptions{ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
		if a.Key == "time" {
			return slog.Attr{}
		}
		return a
	}})).Info("s", "k", 1)
	fmt.Print(b.String())
	color.NoColor = false
	fmt.Printf("%q\n", color.New(color.FgRed, color.Bold).Sprintf("r%d", 1))
}

func services() {
	mr, err := miniredis.Run()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer mr.Close()
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()
	fmt.Println(rdb.Set(ctx, "k", "v", time.Minute).Result())
	fmt.Println(rdb.Get(ctx, "k").Result())
	_, err = rdb.Get(ctx, "none").Result()
	fmt.Println(err == redis.Nil, err)
	cmds, err := rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		p.Incr(ctx, "n")
		p.IncrBy(ctx, "n", 4)
		p.HSet(ctx, "h", "f", 1, "g", "x")
		p.HGetAll(ctx, "h")
		return nil
	})
	fmt.Println(len(cmds), err, cmds[1].(*redis.IntCmd).Val(), cmds[3].(*redis.MapStringStringCmd).Val())
	fmt.Println(rdb.Eval(ctx, "return {KEYS[1], ARGV[1] + 1}", []string{"a"}, 4).Result())
	sub := rdb.Subscribe(ctx, "ch")
	sub.Receive(ctx)
	rdb.Publish(ctx, "ch", "msg")
	msg, err := sub.ReceiveMessage(ctx)
	fmt.Println(msg.Channel, msg.Payload, err)
	sub.Close()

	reg := prometheus.NewRegistry()
	cv := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "reqs_total", Help: "r"}, []string{"code"})
	h := prometheus.NewHistogram(prometheus.HistogramOpts{Name: "lat", Buckets: []float64{1, 2}})
	reg.MustRegister(cv, h)
	cv.WithLabelValues("200").Add(3)
	h.Observe(1.5)
	mfs, err := reg.Gather()
	fmt.Println(len(mfs), err, testutil.ToFloat64(cv.WithLabelValues("200")))
	for _, mf := range mfs {
		fmt.Println(mf.GetName(), mf.GetType(), len(mf.GetMetric()))
	}
	fmt.Println(testutil.CollectAndCompare(cv, strings.NewReader("# HELP reqs_total r\n# TYPE reqs_total counter\nreqs_total{code=\"200\"} 3\n")))
}

func misc() {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(`<ul><li class="a">1<li>2<li class="a b">3</ul>`))
	fmt.Println(doc.Find("li.a").Map(func(i int, s *goquery.Selection) string { return fmt.Sprint(i, s.Text()) }), err)
	var tb bytes.Buffer
	t := tablewriter.NewWriter(&tb)
	t.Header("Name", "N")
	t.Append("a", 1)
	t.Append("bcd", 22)
	fmt.Println(t.Render())
	fmt.Print(tb.String())
	c, _ := lru.NewWithEvict[string, int](2, func(k string, v int) { fmt.Println("evict", k, v) })
	c.Add("a", 1)
	c.Add("b", 2)
	c.Get("a")
	c.Add("c", 3)
	fmt.Println(c.Keys(), lo.Map(c.Values(), func(v, i int) string { return fmt.Sprint(v * i) }), lo.GroupBy([]int{1, 2, 3}, func(i int) bool { return i%2 == 0 }))
	pc := cache.New(time.Minute, 0)
	pc.Set("k", 5, cache.DefaultExpiration)
	n, err := pc.IncrementInt("k", 2)
	fmt.Println(n, err)
	fmt.Println(uuid.NewSHA1(uuid.NameSpaceDNS, []byte("go.dev")), uuid.MustParse("6ba7b810-9dad-11d1-80b4-00c04fd430c8").Version())
	var me *multierror.Error
	me = multierror.Append(me, errors.New("one"), fmt.Errorf("two: %w", os.ErrNotExist))
	fmt.Println(me, errors.Is(me, os.ErrNotExist))
	tries := 0
	err = backoff.Retry(func() error {
		tries++
		if tries < 3 {
			return errors.New("again")
		}
		return nil
	}, backoff.WithMaxRetries(backoff.NewConstantBackOff(time.Millisecond), 5))
	fmt.Println(tries, err)
	sched, err := cron.ParseStandard("*/15 2 * * 1-5")
	fmt.Println(sched.Next(time.Date(2026, 12, 24, 3, 0, 0, 0, time.UTC)), err)
	g, ctx := errgroup.WithContext(context.Background())
	lim := rate.NewLimiter(rate.Every(time.Millisecond), 1)
	for i := range 3 {
		g.Go(func() error {
			if err := lim.Wait(ctx); err != nil {
				return err
			}
			if i == 2 {
				return fmt.Errorf("task %d", i)
			}
			return nil
		})
	}
	fmt.Println(g.Wait())
	dir, _ := os.MkdirTemp("", "w")
	defer os.RemoveAll(dir)
	w, err := fsnotify.NewWatcher()
	if err != nil {
		fmt.Println(err)
		return
	}
	defer w.Close()
	w.Add(dir)
	os.WriteFile(dir+"/f", []byte("x"), 0o600)
	ev := <-w.Events
	fmt.Println(strings.TrimPrefix(ev.Name, dir), ev.Op)
}

func main() {
	config()
	encoders()
	logs()
	services()
	misc()
}
