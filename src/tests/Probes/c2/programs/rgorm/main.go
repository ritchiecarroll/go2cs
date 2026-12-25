package main

import (
	"fmt"

	"gorm.io/gorm/migrator"
	"gorm.io/gorm/schema"
)

func main() {
	fmt.Println(schema.NamingStrategy{}.TableName("UserAccount"), migrator.Config{}.CreateIndexAfterCreateTable)
}
