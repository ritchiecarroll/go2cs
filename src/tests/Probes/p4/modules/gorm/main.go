package main

import (
	"fmt"
	"gorm.io/gorm"
	"gorm.io/gorm/utils/tests"
)

type User struct {
	ID   uint
	Name string
}

func main() {
	db, err := gorm.Open(tests.DummyDialector{}, &gorm.Config{DryRun: true})
	fmt.Println("RESULT open", err)
	s := db.Where("name = ?", "a").Order("id").Limit(2).Find(&[]User{}).Statement
	fmt.Println("RESULT", s.SQL.String(), s.Vars)
	c := db.Create(&User{Name: "b"}).Statement
	fmt.Println("RESULT", c.SQL.String(), c.Vars)
}
