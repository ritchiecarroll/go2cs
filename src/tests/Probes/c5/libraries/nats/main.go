package main

import (
	"bufio"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nuid"
)

// server is a NATS server for one client: enough of the protocol for publish, subscribe and request.
func server(l net.Listener) {
	c, err := l.Accept()
	if err != nil {
		return
	}
	fmt.Fprintf(c, "INFO {\"server_id\":\"T\",\"version\":\"2.10.0\",\"max_payload\":64,\"proto\":1,\"headers\":true,\"client_id\":5}\r\n")
	subs := map[string]string{}
	r := bufio.NewReader(c)
	for {
		line, err := r.ReadString('\n')
		if err != nil {
			return
		}
		f := strings.Fields(line)
		switch strings.ToUpper(f[0]) {
		case "PING":
			fmt.Fprint(c, "PONG\r\n")
		case "SUB":
			subs[f[1]] = f[len(f)-1]
		case "PUB":
			payload, _ := r.ReadString('\n')
			reply := ""
			if len(f) == 4 {
				reply = f[2] + " "
			}
			for subject, sid := range subs {
				if subject == f[1] || strings.HasSuffix(subject, "*") && strings.HasPrefix(f[1], subject[:len(subject)-1]) {
					fmt.Fprintf(c, "MSG %s %s %s%d\r\n%s", f[1], sid, reply, len(payload)-2, payload)
				}
			}
		}
	}
}

func main() {
	free, _ := net.Listen("tcp", "127.0.0.1:0")
	addr := free.Addr().String()
	free.Close()
	_, err := nats.Connect("nats://"+addr, nats.Timeout(2*time.Second))
	fmt.Println(err, errors.Is(err, nats.ErrNoServers))
	l, _ := net.Listen("tcp", "127.0.0.1:0")
	defer l.Close()
	go server(l)
	closed := make(chan bool)
	nc, err := nats.Connect("nats://"+l.Addr().String(), nats.Name("ten"), nats.NoReconnect(), nats.ClosedHandler(func(*nats.Conn) { close(closed) }))
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(nc.Status(), nc.ConnectedServerId(), nc.MaxPayload())
	got := make(chan *nats.Msg, 1)
	nc.Subscribe("foo", func(m *nats.Msg) { got <- m })
	fmt.Println(nc.Publish("foo", []byte("Hello World")))
	m := <-got
	fmt.Printf("Received a message: %s on %s\n", m.Data, m.Subject)
	sub, err := nc.SubscribeSync("sync")
	nc.Publish("sync", []byte("one"))
	m, err = sub.NextMsg(5 * time.Second)
	fmt.Println(string(m.Data), err)
	_, err = sub.NextMsg(50 * time.Millisecond)
	fmt.Println(err, errors.Is(err, nats.ErrTimeout))
	nc.Subscribe("help", func(m *nats.Msg) { m.Respond([]byte("I can help: " + string(m.Data))) })
	m, err = nc.Request("help", []byte("help me"), 5*time.Second)
	if err == nil {
		fmt.Println(string(m.Data), regexp.MustCompile(`^_INBOX\.`).MatchString(m.Subject))
	} else {
		fmt.Println(err)
	}
	fmt.Println(nc.Publish("foo", make([]byte, 100)), nc.Publish("", nil), len(nuid.Next()))
	fmt.Println(sub.Unsubscribe(), sub.IsValid(), nc.Stats().OutMsgs)
	fmt.Println(nc.Drain())
	<-closed
	fmt.Println(nc.Status(), nc.Publish("foo", nil))
}
