package main

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/locales/en"
	ut "github.com/go-playground/universal-translator"
	"github.com/go-playground/validator/v10"
	entr "github.com/go-playground/validator/v10/translations/en"
)

type User struct {
	FirstName      string            `validate:"required"`
	LastName       string            `validate:"required"`
	Age            uint8             `validate:"gte=0,lte=130"`
	Email          string            `json:"e-mail" validate:"required,email"`
	Gender         string            `validate:"oneof=male female prefer_not_to"`
	FavouriteColor string            `validate:"iscolor"`
	Addresses      []*Address        `validate:"required,dive,required"`
	Tags           map[string]string `validate:"dive,keys,min=2,endkeys,required"`
	Pass           string            `validate:"required_with=Again"`
	Again          string            `validate:"eqfield=Pass"`
	Cool           string            `validate:"is-cool"`
}

type Address struct {
	Street string `validate:"required"`
	City   string `validate:"required"`
	Planet string `validate:"required"`
	Phone  string `validate:"omitempty,e164"`
}

func main() {
	validate := validator.New(validator.WithRequiredStructEnabled())
	validate.RegisterTagNameFunc(func(f reflect.StructField) string { return strings.SplitN(f.Tag.Get("json"), ",", 2)[0] })
	fmt.Println(validate.RegisterValidation("is-cool", func(fl validator.FieldLevel) bool {
		return fl.Field().String() == "" || strings.HasPrefix(fl.Field().String(), "cool")
	}))
	validate.RegisterStructValidation(func(sl validator.StructLevel) {
		u := sl.Current().Interface().(User)
		if u.FirstName == u.LastName {
			sl.ReportError(u.LastName, "LastName", "LastName", "same", "")
		}
	}, User{})
	loc := en.New()
	trans, _ := ut.New(loc, loc).GetTranslator("en")
	fmt.Println(entr.RegisterDefaultTranslations(validate, trans))
	user := &User{FirstName: "Badger", LastName: "Badger", Age: 135, Gender: "x", Email: "Badger.Smith@", FavouriteColor: "#000-", Addresses: []*Address{{Street: "Eavesdown Docks", Planet: "Persphone", Phone: "none"}, nil}, Tags: map[string]string{"k": "v"}, Again: "z", Cool: "hot"}
	err := validate.Struct(user)
	var ves validator.ValidationErrors
	if errors.As(err, &ves) {
		for _, e := range ves {
			fmt.Println(e.Namespace(), e.Field(), e.StructNamespace(), e.StructField(), e.Tag(), e.ActualTag(), e.Kind(), e.Type(), e.Value() == nil, e.Param())
			fmt.Println("  ", e)
			fmt.Println("  ", e.Translate(trans))
		}
	}
	good := User{FirstName: "A", LastName: "B", Age: 3, Email: "a@b.co", Gender: "female", FavouriteColor: "rgb(1,2,3)", Addresses: []*Address{{"s", "c", "p", "+4912345678"}}}
	fmt.Println(validate.Struct(good))
	var inv *validator.InvalidValidationError
	fmt.Println(errors.As(validate.Struct(5), &inv), inv)
	for _, c := range []struct {
		v   any
		tag string
	}{{"joeybloggs.gmail.com", "required,email"}, {"127.0.0.1", "ipv4"}, {"::1", "ipv6"}, {"https://x.y/z?q", "url"}, {"550e8400-e29b-41d4-a716-446655440000", "uuid4"}, {"abc", "len=3,alpha"}, {[]int{1, 2, 2}, "unique"}, {5, "min=6"}, {"2026-13-01", "datetime=2006-01-02"}, {"4111111111111111", "credit_card"}, {"aGk=", "base64"}, {map[string]int{"a": 1}, "gt=1"}, {"", "omitempty,hostname"}, {"a b", "excludesall= "}} {
		fmt.Println(c.tag, validate.Var(c.v, c.tag))
	}
	fmt.Println(validate.VarWithValue("a", "b", "eqcsfield"))
	func() {
		defer func() { fmt.Println("recovered:", recover()) }()
		validate.Var("x", "nonsense")
	}()
}
