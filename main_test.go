package main

import "testing"

func TestListenAddress(t *testing.T) {
	t.Setenv("PORT", "")
	t.Setenv("HTTP_ADDR", "")
	if got := listenAddress(); got != "127.0.0.1:8080" {
		t.Fatalf("local default: %s", got)
	}
	t.Setenv("HTTP_ADDR", "127.0.0.1:18080")
	if got := listenAddress(); got != "127.0.0.1:18080" {
		t.Fatalf("local override: %s", got)
	}
	t.Setenv("PORT", "10000")
	if got := listenAddress(); got != "0.0.0.0:10000" {
		t.Fatalf("Render address: %s", got)
	}
}
