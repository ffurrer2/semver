// SPDX-License-Identifier: MIT

package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestLeadingV(t *testing.T) {
	t.Cleanup(func() {
		rootCmd.SetArgs(nil)
		rootCmd.SetOut(nil)
		rootCmd.SetIn(nil)
		if flag := rootCmd.PersistentFlags().Lookup("allow-leading-v"); flag != nil {
			_ = flag.Value.Set(flag.DefValue)
			flag.Changed = false
		}
	})

	for _, tc := range []struct {
		name  string
		args  []string
		stdin string
		want  string
	}{
		{"strict by default", []string{"filter", "v1.2.3", "2.0.0"}, "", "2.0.0\n"},
		{"filter preserves input", []string{"filter", "--allow-leading-v"}, "v1.2.3\nvv1.2.3\nV1.2.3\nv1.02.3\n", "v1.2.3\n"},
		{"sort normalizes versions", []string{"sort", "--allow-leading-v", "v2.0.0", "1.2.3"}, "", "1.2.3\n2.0.0\n"},
		{"compare tags", []string{"--allow-leading-v", "compare", "v1.2.3-rc.1", "v1.2.3"}, "", "-1\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			rootCmd.SetArgs(tc.args)
			rootCmd.SetIn(strings.NewReader(tc.stdin))
			rootCmd.SetOut(&out)
			if err := rootCmd.Execute(); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.want {
				t.Errorf("got %q, want %q", out.String(), tc.want)
			}
		})
	}
}
