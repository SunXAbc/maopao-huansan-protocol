package main

import (
	"context"
	"os"
	"testing"
)

func TestCluster(t *testing.T) {
	dir := os.Getenv("HS_TEST_HOME")
	if dir == "" {
		t.Skip("requires isolated HS_TEST_HOME")
	}
	db, e := database(dir, 27542)
	if e != nil {
		t.Fatal(e)
	}
	defer db.Close()
	var v string
	if e = db.QueryRow(context.Background(), "show server_version").Scan(&v); e != nil {
		t.Fatal(e)
	}
	t.Log("PostgreSQL", v)
}
