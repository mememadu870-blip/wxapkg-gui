package main

import "testing"

func TestIsNewerVersion(t *testing.T) {
	tests := []struct {
		name      string
		candidate string
		current   string
		want      bool
		wantError bool
	}{
		{name: "newer minor version", candidate: "v2.10.0", current: "v2.9.9", want: true},
		{name: "same version", candidate: "v2.1.1", current: "v2.1.1"},
		{name: "stable release after prerelease", candidate: "v2.1.1", current: "v2.1.1-rc.1", want: true},
		{name: "older stable release", candidate: "v2.1.0", current: "v2.1.1"},
		{name: "invalid release tag", candidate: "latest", current: "v2.1.1", wantError: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := isNewerVersion(test.candidate, test.current)
			if (err != nil) != test.wantError {
				t.Fatalf("isNewerVersion() error = %v, wantError %t", err, test.wantError)
			}
			if err == nil && got != test.want {
				t.Fatalf("isNewerVersion() = %t, want %t", got, test.want)
			}
		})
	}
}
