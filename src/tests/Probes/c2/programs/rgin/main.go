package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"

	"github.com/gin-gonic/gin"
)

type user struct {
	Name string `json:"name" binding:"required"`
	Age  int    `json:"age" binding:"gte=18"`
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.POST("/user", func(c *gin.Context) {
		var u user
		if err := c.ShouldBindJSON(&u); err != nil {
			c.String(http.StatusBadRequest, err.Error())
			return
		}
		c.String(http.StatusOK, u.Name)
	})
	for _, s := range []string{`{"name":"ann","age":20}`, `{"name":"bob","age":3}`} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest("POST", "/user", strings.NewReader(s)))
		fmt.Println(w.Code, w.Body.String())
	}
}
