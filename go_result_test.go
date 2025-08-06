package main

import (
	"testing"

	"github.com/Davidc2525/go_result/result"
)

func TestResult(t *testing.T) {

	var r *result.Result[int] = nil

	if r.OK() {
		t.Fatalf("%#v", r.Val())
	} else {
		t.Logf("%s", r.Err())
	}

	var r2 *result.Result[int] = result.Ok(25)

	if r2.OK() {
		t.Logf("%#v", r2.Val())
	} else {
		t.Fatalf("%s", r2.Err())
	}

	r3 := result.Err[int]()

	if r3.OK() {
		t.Fatalf("%#v", r3.Val())
	} else {
		t.Logf("%s", r3.Err())
	}
}
