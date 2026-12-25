package mw

import awshttp "example.com/u4/aws/http"

func Wrap(c int) error { return awshttp.Wrap(c) }
