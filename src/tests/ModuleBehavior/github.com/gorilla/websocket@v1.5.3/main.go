// The sample program for github.com/gorilla/websocket v1.5.3: a server and a client in one process, over the loopback.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gorilla/websocket"
)

func main() {
	up := websocket.Upgrader{}
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		for {
			t, b, err := c.ReadMessage()
			if err != nil {
				return
			}
			c.WriteMessage(t, []byte(strings.ToUpper(string(b))))
		}
	}))
	defer s.Close()
	c, r, err := (&websocket.Dialer{}).Dial("ws"+strings.TrimPrefix(s.URL, "http"), nil)
	fmt.Println(r.StatusCode, err)
	for _, m := range []string{"hello", strings.Repeat("ab", 40000)} {
		c.WriteMessage(websocket.TextMessage, []byte(m))
		t, b, err := c.ReadMessage()
		fmt.Println(t == websocket.TextMessage, len(b), string(b[:4]), err)
	}
	c.WriteMessage(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.CloseNormalClosure, "bye"))
	_, _, err = c.ReadMessage()
	fmt.Println(websocket.IsCloseError(err, websocket.CloseNormalClosure), err)
}
