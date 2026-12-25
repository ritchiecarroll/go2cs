package main

import (
	"fmt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type User struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(mysql.New(mysql.Config{DSN: "u:p@tcp(127.0.0.1:1)/d", SkipInitializeWithVersion: true}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	fmt.Println("RESULT open", err)
	s := db.Where("name = ?", "a").Limit(2).Find(&[]User{}).Statement
	fmt.Println("RESULT", s.SQL.String(), s.Vars)
}
