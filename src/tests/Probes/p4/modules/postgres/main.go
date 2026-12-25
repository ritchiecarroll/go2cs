package main

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type User struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: "port=1 user=u dbname=d"}),
		&gorm.Config{DryRun: true, DisableAutomaticPing: true})
	fmt.Println("RESULT open", err)
	s := db.Where("name = ?", "a").Limit(2).Find(&[]User{}).Statement
	fmt.Println("RESULT", s.SQL.String(), s.Vars)
	c := db.Create(&User{Name: "b"}).Statement
	fmt.Println("RESULT", c.SQL.String(), c.Vars)
}
