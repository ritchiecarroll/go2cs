package main

var started = boot()

func boot() string { return "booted" }

func init() { started += "+init" }
