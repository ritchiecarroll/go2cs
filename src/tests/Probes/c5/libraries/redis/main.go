package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// serve is a Redis server for the commands the program sends.
type store struct {
	sync.Mutex
	kv   map[string]string
	hash map[string]map[string]string
}

func (s *store) serve(c net.Conn) {
	r := bufio.NewReader(c)
	line := func() string { l, _ := r.ReadString('\n'); return strings.TrimSpace(l) }
	for {
		h := line()
		if h == "" {
			return
		}
		n, _ := strconv.Atoi(h[1:])
		args := make([]string, n)
		for i := range args {
			size, _ := strconv.Atoi(line()[1:])
			b := make([]byte, size+2)
			io.ReadFull(r, b)
			args[i] = string(b[:size])
		}
		s.Lock()
		out := s.do(args)
		s.Unlock()
		io.WriteString(c, out)
	}
}

func bulk(v string) string { return fmt.Sprintf("$%d\r\n%s\r\n", len(v), v) }

func (s *store) do(a []string) string {
	switch strings.ToLower(a[0]) {
	case "ping":
		return "+PONG\r\n"
	case "set":
		s.kv[a[1]] = a[2]
		return "+OK\r\n"
	case "get":
		if v, ok := s.kv[a[1]]; ok {
			return bulk(v)
		}
		return "$-1\r\n"
	case "incr":
		n, err := strconv.Atoi(s.kv[a[1]])
		if err != nil && s.kv[a[1]] != "" {
			return "-ERR value is not an integer or out of range\r\n"
		}
		s.kv[a[1]] = strconv.Itoa(n + 1)
		return fmt.Sprintf(":%d\r\n", n+1)
	case "hset":
		if s.hash[a[1]] == nil {
			s.hash[a[1]] = map[string]string{}
		}
		for i := 2; i+1 < len(a); i += 2 {
			s.hash[a[1]][a[i]] = a[i+1]
		}
		return fmt.Sprintf(":%d\r\n", (len(a)-2)/2)
	case "hgetall":
		m := s.hash[a[1]]
		keys := []string{}
		for k := range m {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		o := fmt.Sprintf("*%d\r\n", 2*len(m))
		for _, k := range keys {
			o += bulk(k) + bulk(m[k])
		}
		return o
	case "mget":
		o := fmt.Sprintf("*%d\r\n", len(a)-1)
		for _, k := range a[1:] {
			o += s.do([]string{"get", k})
		}
		return o
	case "zrangebyscore", "zrange":
		return "*4\r\n" + bulk("a") + bulk("1") + bulk("b") + bulk("2.5")
	}
	return "-ERR unknown command '" + a[0] + "'\r\n"
}

type model struct {
	Name string  `redis:"name"`
	N    int     `redis:"n"`
	F    float64 `redis:"f"`
	B    bool    `redis:"b"`
}

func main() {
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	s := &store{kv: map[string]string{}, hash: map[string]map[string]string{}}
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go s.serve(c)
		}
	}()
	ctx := context.Background()
	rdb := redis.NewClient(&redis.Options{Addr: l.Addr().String(), Password: "", DB: 0, Protocol: 2, DisableIdentity: true, MaxRetries: -1})
	defer rdb.Close()
	fmt.Println(rdb.Ping(ctx))
	if err := rdb.Set(ctx, "key", "value", 0).Err(); err != nil {
		panic(err)
	}
	val, err := rdb.Get(ctx, "key").Result()
	fmt.Println("key", val, err)
	val2, err := rdb.Get(ctx, "key2").Result()
	if err == redis.Nil {
		fmt.Println("key2 does not exist", val2 == "")
	} else {
		fmt.Println(err)
	}
	fmt.Println(rdb.Set(ctx, "n", 41, time.Hour), rdb.Incr(ctx, "n"))
	n, err := rdb.Get(ctx, "n").Int64()
	fmt.Println(n, err, rdb.Incr(ctx, "key").Err())
	_, err = rdb.Get(ctx, "key").Int()
	fmt.Println(err)
	fmt.Println(rdb.HSet(ctx, "h", model{"x", 3, 1.25, true}).Result())
	var m model
	fmt.Println(rdb.HGetAll(ctx, "h").Scan(&m), m)
	fmt.Println(rdb.HGetAll(ctx, "h").Val())
	fmt.Println(rdb.MGet(ctx, "key", "none", "n").Result())
	fmt.Println(rdb.ZRangeWithScores(ctx, "z", 0, -1).Result())
	cmds, err := rdb.Pipelined(ctx, func(p redis.Pipeliner) error {
		p.Incr(ctx, "pipe")
		p.Get(ctx, "nothing")
		p.Get(ctx, "pipe")
		return nil
	})
	fmt.Println(len(cmds), err, cmds[0], cmds[2].(*redis.StringCmd).Val())
	fmt.Println(rdb.Do(ctx, "nope", 1).Err())
	tctx, cancel := context.WithCancel(ctx)
	cancel()
	fmt.Println(errors.Is(rdb.Get(tctx, "key").Err(), context.Canceled))
	bad := redis.NewClient(&redis.Options{Addr: l.Addr().String(), Dialer: func(context.Context, string, string) (net.Conn, error) { return nil, errors.New("no route") }, MaxRetries: -1})
	fmt.Println(bad.Ping(ctx).Err())
	o, err := redis.ParseURL("redis://user:pw@127.0.0.1:6380/3?dial_timeout=3s&read_timeout=6s")
	fmt.Println(o.Addr, o.Username, o.Password, o.DB, o.DialTimeout, o.ReadTimeout, err)
	_, err = redis.ParseURL("http://x")
	fmt.Println(err, rdb.PoolStats().TotalConns)
}
