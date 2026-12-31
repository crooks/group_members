package main

import (
	"slices"
	"strings"
	"testing"
)

func TestGroupMembers(t *testing.T) {
	const data = "staff2:x:49:zed\nstaff:x:50:carol,alice,bob2,bob,alice\nempty:x:51:\n"
	tests := []struct {
		group   string
		want    []string
		wantErr bool
	}{
		{"staff", []string{"alice", "bob", "bob2", "carol"}, false},
		{"empty", nil, false},
		{"missing", nil, true},
	}
	for _, tt := range tests {
		got, err := groupMembers(strings.NewReader(data), tt.group)
		if (err != nil) != tt.wantErr {
			t.Errorf("%s: unexpected error state: %v", tt.group, err)
		}
		if !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %v, want %v", tt.group, got, tt.want)
		}
	}
}

func TestRealNames(t *testing.T) {
	const data = "alice:x:1:1:Alice Smith,Room 1,555:/home/alice:/bin/sh\n" +
		"bob:x:2:2:Bob Jones:/home/bob:/bin/sh\n" +
		"carol:x:3:3::/home/carol:/bin/sh\nmalformed\n"
	got, err := realNames(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{"alice": "Alice Smith", "bob": "Bob Jones", "carol": ""}
	if len(got) != len(want) {
		t.Errorf("got %v, want %v", got, want)
	}
	for user, name := range want {
		if n, ok := got[user]; !ok || n != name {
			t.Errorf("%s: got %q, want %q", user, n, name)
		}
	}
}
