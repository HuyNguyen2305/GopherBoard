package main

import (
	"strings"
	"testing"
)

// The startup log names the Mongo host and never the connection string, which holds the password.
func TestMongoHostHidesCredentials(t *testing.T) {
	got := mongoHost("mongodb+srv://someone:hunter2@cluster0.example.mongodb.net/")
	if got != "cluster0.example.mongodb.net" || strings.Contains(got, "hunter2") {
		t.Fatalf("mongoHost = %q", got)
	}
	if got := mongoHost("not a uri"); strings.Contains(got, "not") && got != "(unparsed URI)" {
		t.Fatalf("unparsed URI leaked: %q", got)
	}
}
