package main

import "fmt"

type App struct{ n int }

func (a *App) Main() { fmt.Println("App.Main", a.n) }

func Main() { fmt.Println("in Main") }

func main() {
	Main()
	(&App{2}).Main()
	f := Main
	f()
}
