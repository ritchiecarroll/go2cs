package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{ReadBufferSize: 1024, WriteBufferSize: 64, Subprotocols: []string{"chat"}, EnableCompression: true}

func echo(w http.ResponseWriter, r *http.Request) {
	c, err := upgrader.Upgrade(w, r, http.Header{"X-Up": {"1"}})
	if err != nil {
		return
	}
	defer c.Close()
	for {
		mt, message, err := c.ReadMessage()
		if err != nil {
			return
		}
		if string(message) == "close" {
			c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(4001, "bye"), time.Now().Add(time.Second))
			return
		}
		if string(message) == "json" {
			c.WriteJSON(map[string]any{"b": 1, "a": []int{1}})
			continue
		}
		if err = c.WriteMessage(mt, message); err != nil {
			return
		}
	}
}

func main() {
	s := httptest.NewServer(http.HandlerFunc(echo))
	defer s.Close()
	u := "ws" + strings.TrimPrefix(s.URL, "http")
	d := websocket.Dialer{Subprotocols: []string{"chat", "x"}, HandshakeTimeout: 5 * time.Second, EnableCompression: true}
	c, resp, err := d.Dial(u, nil)
	fmt.Println(err, resp.StatusCode, resp.Header.Get("X-Up"), c.Subprotocol(), resp.Header.Get("Sec-Websocket-Extensions"))
	for _, m := range []string{"hello", "", strings.Repeat("long ", 30000), "héé 😀"} {
		if err := c.WriteMessage(websocket.TextMessage, []byte(m)); err != nil {
			fmt.Println(err)
		}
		mt, b, err := c.ReadMessage()
		fmt.Println(mt, len(b), string(b) == m, err)
	}
	c.WriteMessage(websocket.BinaryMessage, []byte{0, 1, 255})
	mt, b, _ := c.ReadMessage()
	fmt.Println(mt, b)
	c.WriteMessage(websocket.TextMessage, []byte("json"))
	var v struct {
		A []int
		B int
	}
	fmt.Println(c.ReadJSON(&v), v)
	pong := make(chan string, 1)
	c.SetPongHandler(func(s string) error { pong <- s; return nil })
	c.WriteControl(websocket.PingMessage, []byte("ping!"), time.Now().Add(time.Second))
	w, _ := c.NextWriter(websocket.TextMessage)
	io.WriteString(w, "part one, ")
	io.WriteString(w, strings.Repeat("part two ", 20))
	w.Close()
	_, r, _ := c.NextReader()
	all, _ := io.ReadAll(r)
	fmt.Println(len(all), <-pong)
	c.WriteMessage(websocket.TextMessage, []byte("close"))
	_, _, err = c.ReadMessage()
	var ce *websocket.CloseError
	fmt.Println(err, errors.As(err, &ce), ce.Code, websocket.IsCloseError(err, 4001), websocket.IsUnexpectedCloseError(err, 4001))
	c.Close()
	fmt.Println(c.WriteMessage(websocket.TextMessage, nil) != nil)
	_, resp, err = websocket.DefaultDialer.Dial(strings.Replace(u, "ws", "http", 1), nil)
	fmt.Println(err, resp == nil)
	res, _ := http.Get(s.URL)
	body, _ := io.ReadAll(res.Body)
	fmt.Println(res.StatusCode, string(body))
	c2, _, _ := websocket.DefaultDialer.Dial(u, nil)
	c2.SetReadLimit(3)
	c2.WriteMessage(websocket.TextMessage, []byte("too long"))
	_, _, err = c2.ReadMessage()
	fmt.Println(err)
	c2.Close()
	c3, _, _ := websocket.DefaultDialer.Dial(u, nil)
	c3.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
	_, _, err = c3.ReadMessage()
	var ne interface{ Timeout() bool }
	fmt.Println(errors.As(err, &ne) && ne.Timeout())
	c3.Close()
}
