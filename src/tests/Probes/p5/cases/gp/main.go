package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/logger"
)

type Company struct {
	ID   uint
	Name string `gorm:"uniqueIndex;size:80"`
}

type Address struct {
	Street, City string
}

type Tag struct {
	ID    uint
	Name  string
	Users []*User `gorm:"many2many:user_tags"`
}

type Order struct {
	ID     uint
	UserID uint
	Total  float64
	Items  map[string]int `gorm:"serializer:json"`
}

type User struct {
	gorm.Model
	Name      string `gorm:"index"`
	Age       int    `gorm:"default:18"`
	Email     *string
	Home      Address `gorm:"embedded;embeddedPrefix:home_"`
	CompanyID *uint
	Company   *Company
	Orders    []Order
	Tags      []*Tag `gorm:"many2many:user_tags"`
	hooked    int
}

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.Name == "" {
		return errors.New("no name")
	}
	u.hooked++
	return nil
}

func (u *User) AfterFind(tx *gorm.DB) error { u.hooked += 10; return nil }

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func older(n int) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB { return db.Where("age > ?", n) }
}

func main() {
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Discard, NowFunc: func() time.Time { return now }, TranslateError: true})
	must(err)
	sq, err := db.DB()
	must(err)
	sq.SetMaxOpenConns(1)
	must(db.AutoMigrate(&Company{}, &User{}, &Tag{}, &Order{}))
	must(db.AutoMigrate(&Company{}, &User{}, &Tag{}, &Order{}))
	for _, t := range []any{&User{}, &Order{}, "user_tags"} {
		cols, err := db.Migrator().ColumnTypes(t)
		must(err)
		for _, c := range cols {
			n, ok := c.Nullable()
			fmt.Print(c.Name(), " ", c.DatabaseTypeName(), " ", n, ok, "; ")
		}
		fmt.Println()
	}
	mail := "ann@example.com"
	acme := Company{Name: "acme"}
	users := []User{
		{Name: "ann", Age: 30, Email: &mail, Home: Address{"Main 1", "Oslo"}, Company: &acme,
			Orders: []Order{{Total: 1.5, Items: map[string]int{"a": 1}}, {Total: 2.25}}, Tags: []*Tag{{Name: "red"}, {Name: "blue"}}},
		{Name: "bob"}, {Name: "cid", Age: 55},
	}
	r := db.Create(&users)
	fmt.Println(r.RowsAffected, r.Error, users[0].ID, users[1].Age, users[0].hooked, *users[0].CompanyID)
	fmt.Println(db.Create(&User{}).Error)
	err = db.Create(&Company{Name: "acme"}).Error
	fmt.Println(err != nil, errors.Is(err, gorm.ErrDuplicatedKey))
	var got User
	must(db.Preload("Orders", func(d *gorm.DB) *gorm.DB { return d.Order("total desc") }).Preload(clause.Associations).Joins("Company").First(&got, "users.name = ?", "ann").Error)
	b, _ := json.Marshal(got)
	fmt.Println(string(b), got.hooked)
	fmt.Println(errors.Is(db.First(&User{}, 99).Error, gorm.ErrRecordNotFound))
	var names []string
	must(db.Model(&User{}).Scopes(older(20)).Order("name desc").Pluck("name", &names).Error)
	fmt.Println(names)
	fmt.Println(db.Model(&User{}).Where(map[string]any{"name": "bob"}).Updates(User{Age: 40, Home: Address{City: "Rome"}}).RowsAffected)
	fmt.Println(db.Model(&User{}).Where("name = ?", "cid").UpdateColumn("age", gorm.Expr("age + ?", 5)).RowsAffected)
	must(db.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "name"}}, DoUpdates: clause.AssignmentColumns([]string{"name"})}).Create(&Company{Name: "acme"}).Error)
	err = db.Transaction(func(tx *gorm.DB) error {
		must(tx.Create(&User{Name: "tmp"}).Error)
		must(tx.Transaction(func(t2 *gorm.DB) error { return t2.Delete(&User{}, "name = ?", "bob").Error }))
		return errors.New("roll back")
	})
	fmt.Println(err)
	must(db.Delete(&User{}, "name = ?", "cid").Error)
	var n, all int64
	db.Model(&User{}).Count(&n)
	db.Unscoped().Model(&User{}).Count(&all)
	fmt.Println(n, all)
	type stat struct {
		City string
		N    int
		Avg  float64
	}
	var st []stat
	must(db.Model(&User{}).Select("home_city as city, count(*) as n, avg(age) as avg").Group("home_city").Having("count(*) > ?", 0).Order("city").Scan(&st).Error)
	fmt.Printf("%+v\n", st)
	must(db.Model(&got).Association("Tags").Append(&Tag{Name: "green"}))
	must(db.Model(&got).Association("Tags").Delete(got.Tags[0]))
	fmt.Println(db.Model(&got).Association("Tags").Count())
	var seen []string
	must(db.FindInBatches(&[]User{}, 1, func(tx *gorm.DB, batch int) error { seen = append(seen, fmt.Sprint(batch, tx.RowsAffected)); return nil }).Error)
	fmt.Println(seen)
	s := db.Session(&gorm.Session{DryRun: true}).Clauses(clause.Locking{Strength: "UPDATE"}).Where(db.Where("a = ?", 1).Or("b IN ?", []int{2, 3})).Not("c", 4).Limit(5).Offset(2).Find(&[]Order{}).Statement
	fmt.Println(s.SQL.String(), s.Vars)
	fmt.Println(db.ToSQL(func(tx *gorm.DB) *gorm.DB { return tx.Model(&User{}).Where("id = ?", 7).Limit(1).Find(&[]User{}) }))
	var raw []map[string]any
	must(db.Raw("select name, age from users where age >= @min order by age", map[string]any{"min": 30}).Scan(&raw).Error)
	fmt.Println(raw)
	g, err := gorm.G[User](db).Where("name = ?", "ann").First(db.Statement.Context)
	fmt.Println(g.Name, g.Age, err)
	must(db.Migrator().DropTable(&Order{}, &User{}, &Tag{}, &Company{}, "user_tags"))
	ts, _ := db.Migrator().GetTables()
	fmt.Println(ts)
}
