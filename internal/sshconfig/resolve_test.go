package sshconfig

import (
	"slices"
	"testing"
)

func TestHostFirstAll(t *testing.T) {
	h := &Host{
		Options: []Option{
			{
				Key:   "User",
				Value: "alice",
			},
			{
				Key:   "Port",
				Value: "2200",
			},
			{
				Key:   "User",
				Value: "bob",
			},
		},
	}

	if v, ok := h.First("user"); !ok || v != "alice" {
		t.Fatalf("First = %q, %v", v, ok)
	}
	if _, ok := h.First("Missing"); ok {
		t.Fatal("First should report a missing key")
	}
	if got, want := h.All("USER"), []string{"alice", "bob"}; !slices.Equal(got, want) {
		t.Fatalf("All = %v, want %v", got, want)
	}
	if got := h.All("Missing"); got != nil {
		t.Fatalf("All missing = %v, want nil", got)
	}
}

func TestConfigFirst(t *testing.T) {
	cfg := &Config{
		Defaults: []Option{
			{
				Key:   "User",
				Value: "default",
			},
			{
				Key:   "Port",
				Value: "2200",
			},
			{
				Key:   "IdentityFile",
				Value: "~/.ssh/id_default",
			},
		},
	}
	h := &Host{
		Options: []Option{
			{
				Key:   "user",
				Value: "host",
			},
		},
	}

	if v, ok := cfg.First(h, "USER"); !ok || v != "host" {
		t.Fatalf("host value = %q, %v", v, ok)
	}
	if v, ok := cfg.First(h, "port"); !ok || v != "2200" {
		t.Fatalf("default value = %q, %v", v, ok)
	}
	if _, ok := cfg.First(h, "ProxyJump"); ok {
		t.Fatal("First should report a missing key")
	}
	if got := cfg.IdentityFile(h); got != "~/.ssh/id_default" {
		t.Fatalf("IdentityFile = %q", got)
	}
}

func TestEffectiveExplicit(t *testing.T) {
	cfg := &Config{}
	h := &Host{
		Alias: "prod",
		Options: []Option{
			{
				Key:   "User",
				Value: "deploy",
			},
			{
				Key:   "HostName",
				Value: "10.0.0.1",
			},
			{
				Key:   "Port",
				Value: "2222",
			},
		},
	}
	want := Endpoint{
		User:     "deploy",
		Hostname: "10.0.0.1",
		Port:     "2222",
	}
	if got := cfg.Effective(h); got != want {
		t.Fatalf("Effective = %+v, want %+v", got, want)
	}
}

func TestEffectiveDefaults(t *testing.T) {
	cfg := &Config{
		Defaults: []Option{
			{
				Key:   "User",
				Value: "default",
			},
			{
				Key:   "Port",
				Value: "2200",
			},
		},
	}
	h := &Host{
		Alias: "prod",
	}
	want := Endpoint{
		User:     "default",
		Hostname: "prod",
		Port:     "2200",
	}
	if got := cfg.Effective(h); got != want {
		t.Fatalf("Effective = %+v, want %+v", got, want)
	}
}

func TestEffectiveFallbacks(t *testing.T) {
	t.Run("environment", func(t *testing.T) {
		t.Setenv("USER", "envuser")
		cfg := &Config{}
		h := &Host{
			Alias: "prod",
		}
		want := Endpoint{
			User:     "envuser",
			Hostname: "prod",
			Port:     "22",
		}
		if got := cfg.Effective(h); got != want {
			t.Fatalf("Effective = %+v, want %+v", got, want)
		}
	})

	t.Run("empty environment", func(t *testing.T) {
		t.Setenv("USER", "")
		cfg := &Config{}
		h := &Host{
			Alias: "prod",
		}
		want := Endpoint{
			User:     "user",
			Hostname: "prod",
			Port:     "22",
		}
		if got := cfg.Effective(h); got != want {
			t.Fatalf("Effective = %+v, want %+v", got, want)
		}
	})

	t.Run("empty explicit values", func(t *testing.T) {
		t.Setenv("USER", "envuser")
		cfg := &Config{
			Defaults: []Option{
				{
					Key:   "Port",
					Value: "2200",
				},
			},
		}
		h := &Host{
			Alias: "prod",
			Options: []Option{
				{
					Key:   "User",
					Value: "",
				},
				{
					Key:   "HostName",
					Value: "",
				},
				{
					Key:   "Port",
					Value: "",
				},
			},
		}
		want := Endpoint{
			User:     "envuser",
			Hostname: "prod",
			Port:     "22",
		}
		if got := cfg.Effective(h); got != want {
			t.Fatalf("Effective = %+v, want %+v", got, want)
		}
	})
}

func TestInherited(t *testing.T) {
	cfg := &Config{
		Defaults: []Option{
			{
				Key:   "User",
				Value: "default",
			},
			{
				Key:   "Port",
				Value: "22",
			},
			{
				Key:   "IdentityFile",
				Value: "~/.ssh/id_default",
			},
			{
				Key:   "Port",
				Value: "23",
			},
		},
	}
	h := &Host{
		Options: []Option{
			{
				Key:   "User",
				Value: "host",
			},
		},
	}

	want := []Option{
		{
			Key:   "Port",
			Value: "22",
		},
		{
			Key:   "IdentityFile",
			Value: "~/.ssh/id_default",
		},
		{
			Key:   "Port",
			Value: "23",
		},
	}
	if got := cfg.Inherited(h); !slices.Equal(got, want) {
		t.Fatalf("Inherited = %v, want %v", got, want)
	}
}
