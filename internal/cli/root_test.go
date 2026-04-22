package cli

import (
	"bytes"
	"strings"
	"testing"
)

func TestNewRootCmd(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmd()
	if cmd == nil {
		t.Fatal("expected root command, got nil")
	}

	if got, want := cmd.Use, "simplerdbms"; got != want {
		t.Fatalf("unexpected Use: got %q want %q", got, want)
	}

	if got, want := cmd.Short, "A simple DBMS"; got != want {
		t.Fatalf("unexpected Short: got %q want %q", got, want)
	}
}

func TestNewRootCmd_PersistentFlags(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmd()

	tests := []struct {
		name string
		flag string
		want string
	}{
		{
			name: "log-level default",
			flag: "log-level",
			want: "info",
		},
		{
			name: "log-format default",
			flag: "log-format",
			want: "text",
		},
		{
			name: "data-dir default",
			flag: "data-dir",
			want: "/var/lib/simplerdbms",
		},
		{
			name: "db default",
			flag: "db",
			want: "",
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			f := cmd.PersistentFlags().Lookup(tt.flag)
			if f == nil {
				t.Fatalf("expected persistent flag %q to exist", tt.flag)
			}

			if got := f.DefValue; got != tt.want {
				t.Fatalf("unexpected default for %q: got %q want %q", tt.flag, got, tt.want)
			}
		})
	}
}

func TestNewRootCmd_HasExpectedSubcommands(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmd()

	want := []string{
		"init",
		"info",
		"list",
		"query",
	}

	for _, name := range want {
		name := name
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if sub, _, err := cmd.Find([]string{name}); err != nil || sub == nil || sub.Name() != name {
				t.Fatalf("expected subcommand %q to be registered, got sub=%v err=%v", name, sub, err)
			}
		})
	}
}

func TestNewRootCmd_HasVersionSubcommand(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmd()

	sub, _, err := cmd.Find([]string{"version"})
	if err != nil {
		t.Fatalf("expected to find version subcommand, got error: %v", err)
	}
	if sub == nil {
		t.Fatal("expected version subcommand, got nil")
	}
	if got, want := sub.Name(), "version"; got != want {
		t.Fatalf("unexpected subcommand: got %q want %q", got, want)
	}
}

func TestRootCmd_UnknownCommand_ReturnsError(t *testing.T) {
	t.Parallel()

	cmd := NewRootCmd()

	var stderr bytes.Buffer
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{"does-not-exist"})

	err := cmd.Execute()
	if err == nil {
		t.Fatal("expected error for unknown command, got nil")
	}

	if !strings.Contains(stderr.String(), "unknown command") &&
		!strings.Contains(err.Error(), "unknown command") {
		t.Fatalf("expected unknown command error, got err=%q stderr=%q", err, stderr.String())
	}
}
