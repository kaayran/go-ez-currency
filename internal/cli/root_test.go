package cli

import "testing"

func TestConfigPathFromArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		args []string
		want string
	}{
		{name: "separate value", args: []string{"--config", "/tmp/c.yaml", "list"}, want: "/tmp/c.yaml"},
		{name: "equals form", args: []string{"--config=/tmp/c.yaml"}, want: "/tmp/c.yaml"},
		{name: "absent", args: []string{"--amount", "1", "--from", "USD"}, want: ""},
		{name: "flag without value", args: []string{"--config"}, want: ""},
		{name: "empty", args: nil, want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := configPathFromArgs(tt.args); got != tt.want {
				t.Errorf("configPathFromArgs(%v) = %q, want %q", tt.args, got, tt.want)
			}
		})
	}
}
