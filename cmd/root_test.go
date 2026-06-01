package cmd

import (
	"testing"

	"github.com/spf13/cobra"
)

func TestSkipVersionCheck(t *testing.T) {
	// buildTree builds an "updatecli" root command with the given child tree so
	// that the leaf command's parents resolve as they do at runtime.
	newCmd := func(names ...string) *cobra.Command {
		root := &cobra.Command{Use: "updatecli"}
		parent := root
		var leaf *cobra.Command
		for _, name := range names {
			child := &cobra.Command{Use: name}
			parent.AddCommand(child)
			parent = child
			leaf = child
		}
		if leaf == nil {
			return root
		}
		return leaf
	}

	tests := []struct {
		name     string
		cmd      *cobra.Command
		envSet   bool
		envValue string
		expected bool
	}{
		{
			name:     "pipeline_command_runs_check",
			cmd:      newCmd("apply"),
			expected: false,
		},
		{
			name:     "completion_subcommand_skips",
			cmd:      newCmd("completion", "bash"),
			expected: true,
		},
		{
			name:     "hidden_complete_command_skips",
			cmd:      newCmd(cobra.ShellCompRequestCmd),
			expected: true,
		},
		{
			name:     "hidden_complete_nodesc_command_skips",
			cmd:      newCmd(cobra.ShellCompNoDescRequestCmd),
			expected: true,
		},
		{
			name:     "docs_command_skips",
			cmd:      newCmd("docs"),
			expected: true,
		},
		{
			name:     "man_command_skips",
			cmd:      newCmd("man"),
			expected: true,
		},
		{
			name:     "jsonschema_command_skips",
			cmd:      newCmd("jsonschema"),
			expected: true,
		},
		{
			name:     "env_var_disables_check",
			cmd:      newCmd("apply"),
			envSet:   true,
			envValue: "true",
			expected: true,
		},
		{
			name:     "env_var_false_keeps_check",
			cmd:      newCmd("apply"),
			envSet:   true,
			envValue: "false",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envSet {
				t.Setenv(DisableVersionCheckEnvVar, tt.envValue)
			}
			if got := skipVersionCheck(tt.cmd); got != tt.expected {
				t.Errorf("skipVersionCheck() = %v, want %v", got, tt.expected)
			}
		})
	}
}
