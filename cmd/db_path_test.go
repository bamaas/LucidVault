package main

import (
	"path/filepath"
	"testing"
)

// TestResolveDBPath verifies that the database defaults to .lucidvault.db in
// the vault root and that DB_PATH moves it elsewhere.
func TestResolveDBPath(t *testing.T) {
	tests := []struct {
		name  string
		env   string
		unset bool
		want  string
	}{
		{name: "unset defaults to vault root", unset: true, want: filepath.Join("/vault", ".lucidvault.db")},
		{name: "empty defaults to vault root", env: "", want: filepath.Join("/vault", ".lucidvault.db")},
		{name: "whitespace defaults to vault root", env: "  ", want: filepath.Join("/vault", ".lucidvault.db")},
		{name: "DB_PATH overrides", env: "/state/lucidvault.db", want: "/state/lucidvault.db"},
		{name: "DB_PATH is trimmed", env: " /state/lucidvault.db\n", want: "/state/lucidvault.db"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.unset {
				if err := unsetenv(t, "DB_PATH"); err != nil {
					t.Fatal(err)
				}
			} else {
				t.Setenv("DB_PATH", tt.env)
			}
			if got := resolveDBPath("/vault"); got != tt.want {
				t.Errorf("resolveDBPath(/vault) = %q, want %q", got, tt.want)
			}
		})
	}
}
