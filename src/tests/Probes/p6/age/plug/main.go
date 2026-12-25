// The test plugin of age's own cmd/age/age_test.go, as a program of its own.
// Copyright 2019 The age Authors. All rights reserved. Use of this source code is governed by a BSD-style license
// that can be found in the LICENSE file of filippo.io/age.

package main

import (
	"os"

	"filippo.io/age"
	"filippo.io/age/plugin"
)

func main() {
	p, _ := plugin.New("test")
	p.HandleRecipient(func(data []byte) (age.Recipient, error) { return testPlugin{}, nil })
	p.HandleIdentity(func(data []byte) (age.Identity, error) { return testPlugin{}, nil })
	os.Exit(p.Main())
}

type testPlugin struct{}

func (testPlugin) Wrap(fileKey []byte) ([]*age.Stanza, error) {
	return []*age.Stanza{{Type: "test", Body: fileKey}}, nil
}

func (testPlugin) Unwrap(ss []*age.Stanza) ([]byte, error) {
	if len(ss) == 1 && ss[0].Type == "test" {
		return ss[0].Body, nil
	}
	return nil, age.ErrIncorrectIdentity
}

