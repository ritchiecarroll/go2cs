package lib

type Logger interface{ Println(v ...any) }

type App struct{ Log Logger }
