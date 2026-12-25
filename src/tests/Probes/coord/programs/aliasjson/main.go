package main

import (
	"encoding/json"
	"fmt"
	"time"
)

type MyUser struct {
	ID       int64     `json:"id"`
	Name     string    `json:"name"`
	LastSeen time.Time `json:"lastSeen"`
}

func (u *MyUser) MarshalJSON() ([]byte, error) {
	type Alias MyUser
	return json.Marshal(&struct {
		LastSeen int64 `json:"lastSeen"`
		*Alias
	}{
		LastSeen: u.LastSeen.Unix(),
		Alias:    (*Alias)(u),
	})
}

func (u *MyUser) UnmarshalJSON(data []byte) error {
	type Alias MyUser
	aux := &struct {
		LastSeen int64 `json:"lastSeen"`
		*Alias
	}{
		Alias: (*Alias)(u),
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	u.LastSeen = time.Unix(aux.LastSeen, 0).UTC()
	return nil
}

type Dog struct {
	Name string `json:"name"`
	Born int    `json:"born"`
}

func (d Dog) MarshalJSON() ([]byte, error) {
	type Alias Dog
	return json.Marshal(struct {
		Alias
		Kind string `json:"kind"`
	}{Alias(d), "dog"})
}

func (d *Dog) UnmarshalJSON(data []byte) error {
	type Alias Dog
	var aux struct {
		Alias
		Kind string `json:"kind"`
	}
	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}
	*d = Dog(aux.Alias)
	d.Name += "/" + aux.Kind
	return nil
}

func main() {
	u := &MyUser{1, "Ken", time.Unix(1234567890, 0).UTC()}
	b, err := json.Marshal(u)
	fmt.Println(string(b), err)
	var back MyUser
	err = json.Unmarshal([]byte(`{"id":7,"name":"Rob","lastSeen":99}`), &back)
	fmt.Println(back.ID, back.Name, back.LastSeen, err)
	b, err = json.Marshal(Dog{"Rex", 2020})
	fmt.Println(string(b), err)
	var d Dog
	err = json.Unmarshal(b, &d)
	fmt.Println(d.Name, d.Born, err)
}
