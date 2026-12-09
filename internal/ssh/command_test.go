package ssh

import (
	"errors"
	"os/exec"
	"slices"
	"strings"
	"testing"
)

func TestCommand(t *testing.T) {
	tests := []struct {
		name  string
		alias string
		want  []string
	}{
		{
			name:  "plain",
			alias: "prod",
			want:  []string{"ssh", "-F", "/tmp/config", "prod"},
		},
		{
			name:  "leading dash",
			alias: "-prod",
			want:  []string{"ssh", "-F", "/tmp/config", "--", "-prod"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := Command("/tmp/config", tt.alias)
			if !slices.Equal(cmd.Args, tt.want) {
				t.Fatalf("args = %v, want %v", cmd.Args, tt.want)
			}
		})
	}
}

func TestDescribeResult(t *testing.T) {
	t.Run("clean exit", func(t *testing.T) {
		msg, failed := DescribeResult("prod", nil)
		if failed {
			t.Fatal("clean exit should not fail")
		}
		if !strings.Contains(msg, "disconnected from prod") {
			t.Fatalf("message = %q", msg)
		}
	})

	t.Run("binary missing", func(t *testing.T) {
		msg, failed := DescribeResult("prod", &exec.Error{
			Name: "ssh",
			Err:  exec.ErrNotFound,
		})
		if !failed {
			t.Fatal("missing binary should fail")
		}
		if !strings.Contains(msg, "not found") {
			t.Fatalf("message = %q", msg)
		}
	})

	t.Run("exit error", func(t *testing.T) {
		cmd := exec.Command("sh", "-c", "exit 1")
		err := cmd.Run()
		if err == nil {
			t.Fatal("expected an exit error")
		}
		if _, ok := errors.AsType[*exec.ExitError](err); !ok {
			t.Fatalf("error = %v, want *exec.ExitError", err)
		}
		msg, failed := DescribeResult("prod", err)
		if !failed {
			t.Fatal("exit error should fail")
		}
		if !strings.Contains(msg, "ssh prod") {
			t.Fatalf("message = %q", msg)
		}
	})
}
