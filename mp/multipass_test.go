package mp

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"
)

/*
func TestMultipassInfoGet(t *testing.T) {
	const name = "name"
	tests := []struct {
		name    string
		output  func(cmd string, args ...string) (string, error)
		want    map[string]string
		wantErr bool
	}{
		{
			name: "valid_multipass_output_stopped",
			output: func(cmd string, args ...string) (string, error) {
				return `Name:           k8s-dev
State:          Stopped
Snapshots:      2
IPv4:           --
Release:        --
Image hash:     02dc186dc491 (Ubuntu 24.04 LTS)
CPU(s):         --
Load:           --
Disk usage:     --
Memory usage:   --
Mounts:         --
`, nil
			},
			want: map[string]string{
				"Name":         "k8s-dev",
				"State":        "Stopped",
				"Snapshots":    "2",
				"IPv4":         "--",
				"Release":      "--",
				"Image hash":   "02dc186dc491 (Ubuntu 24.04 LTS)",
				"CPU(s)":       "--",
				"Load":         "--",
				"Disk usage":   "--",
				"Memory usage": "--",
				"Mounts":       "--",
			},
			wantErr: false,
		},
		{
			name: "valid_multipass_output_running",
			output: func(cmd string, args ...string) (string, error) {
				return `Name:           k8s-dev
State:          Running
Snapshots:      0
IPv4:           192.168.64.5
Release:        Ubuntu 24.04 LTS
Image hash:     02dc186dc491 (Ubuntu 24.04 LTS)
CPU(s):         2
Load:           0.00 0.01 0.05
Disk usage:     2.5GiB out of 19.2GiB
Memory usage:   512.0MiB out of 3.8GiB
Mounts:         --
`, nil
			},
			want: map[string]string{
				"Name":         "k8s-dev",
				"State":        "Running",
				"Snapshots":    "0",
				"IPv4":         "192.168.64.5",
				"Release":      "Ubuntu 24.04 LTS",
				"Image hash":   "02dc186dc491 (Ubuntu 24.04 LTS)",
				"CPU(s)":       "2",
				"Load":         "0.00 0.01 0.05",
				"Disk usage":   "2.5GiB out of 19.2GiB",
				"Memory usage": "512.0MiB out of 3.8GiB",
				"Mounts":       "--",
			},
			wantErr: false,
		},
		{
			name: "valid_with_multiple_ip",
			output: func(cmd string, args ...string) (string, error) {
				return `
Name:           k8s-dev
State:          Running
Snapshots:      2
IPv4:           10.83.247.133
                172.17.0.1
Release:        Ubuntu 24.04.3 LTS
Image hash:     02dc186dc491 (Ubuntu 24.04 LTS)
CPU(s):         2
Load:           0.25 0.06 0.02
Disk usage:     2.7GiB out of 19.3GiB
Memory usage:   454.9MiB out of 3.8GiB
Mounts:         --
`, nil
			},
			want: map[string]string{
				"Name":         "k8s-dev",
				"State":        "Running",
				"Snapshots":    "2",
				"IPv4":         "10.83.247.133 172.17.0.1",
				"Release":      "Ubuntu 24.04.3 LTS",
				"Image hash":   "02dc186dc491 (Ubuntu 24.04 LTS)",
				"CPU(s)":       "2",
				"Load":         "0.25 0.06 0.02",
				"Disk usage":   "2.7GiB out of 19.3GiB",
				"Memory usage": "454.9MiB out of 3.8GiB",
				"Mounts":       "--",
			},
			wantErr: false,
		},
		{
			name: "empty_output",
			output: func(cmd string, args ...string) (string, error) {
				return "", nil
			},
			want:    map[string]string{},
			wantErr: false,
		},
		{
			name: "output_with_extra_whitespace_and_blank_lines",
			output: func(cmd string, args ...string) (string, error) {
				return `
Name:           k8s-dev
State:          Running

IPv4:           192.168.64.5

`, nil
			},
			want: map[string]string{
				"Name":  "k8s-dev",
				"State": "Running",
				"IPv4":  "192.168.64.5",
			},
			wantErr: false,
		},
		{
			name: "command_execution_error",
			output: func(cmd string, args ...string) (string, error) {
				return "", fmt.Errorf("multipass command failed: instance not found")
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "malformed_line_no_colon",
			output: func(cmd string, args ...string) (string, error) {
				return `Name:           k8s-dev
State:          Running
InvalidLineWithoutColon
IPv4:           192.168.64.5
`, nil
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "malformed_line_multiple_colons",
			output: func(cmd string, args ...string) (string, error) {
				return `Name:           k8s-dev
State:          Running
IPv4:           192.168.64.5:8080:extra
`, nil
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "output_with_colons_in_value",
			output: func(cmd string, args ...string) (string, error) {
				// This should fail because the split logic expects exactly 2 parts
				return `Name:           k8s-dev
Time:           12:34:56
`, nil
			},
			want:    nil,
			wantErr: true,
		},
		{
			name: "single_valid_line",
			output: func(cmd string, args ...string) (string, error) {
				return `Name:           k8s-dev
`, nil
			},
			want: map[string]string{
				"Name": "k8s-dev",
			},
			wantErr: false,
		},
		{
			name: "output_with_only_whitespace",
			output: func(cmd string, args ...string) (string, error) {
				return `


`, nil
			},
			want:    map[string]string{},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := newMultipassInfo()
			m.output = tt.output
			have, err := m.get(name)
			require.Equal(t, tt.want, have)
			require.Equal(t, tt.wantErr, err != nil)
		})
	}
}
*/

func Test_containsIPWithOptionalPort(t *testing.T) {
	tests := []struct {
		ip   string
		want bool
	}{

		{"192.168.1.1", true},
		{"192.168.1.1:8080", true},
		{"2001:db8::1", true},
		{"[2001:db8::1]:8080", true},
		{"example.com", false},
		{"example.com:8080", false},
		{"not-an-ip", false},
	}
	for _, tt := range tests {
		t.Run("", func(t *testing.T) {
			t.Parallel()
			if containsIPWithOptionalPort(tt.ip) != tt.want {
				t.Errorf("containsIPWithOptionalPort() = %v", tt)
			}
		})
	}
}
