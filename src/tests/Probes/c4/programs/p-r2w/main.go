package main

import (
	"fmt"
	"reflect"
	"sync"
	"time"
)

func main() { var m sync.Mutex; m.Lock(); fmt.Println(reflect.TypeOf(1), time.Second) }
