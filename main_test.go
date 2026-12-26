package main

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheck(t *testing.T) {
	cases := []struct {
		code       int
		body, want string
	}{
		{200, `{"succ":true,"code":1}`, "valid"},
		{200, `{"succ":true,"data":false}`, "invalid"},
		{200, `{"succ":false,"msg":"expired"}`, "invalid"},
		{401, ``, "invalid"},
		{200, `<html>`, "unknown"},
		{500, `{"succ":false}`, "unknown"},
	}
	for _, tc := range cases {
		up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.code)
			io.WriteString(w, tc.body)
		}))
		c := config{url: up.URL, header: "authToken", client: up.Client()}
		if got := c.check(context.Background(), "x").Status; got != tc.want {
			t.Errorf("%d %s: got %s, want %s", tc.code, tc.body, got, tc.want)
		}
		up.Close()
	}
}
