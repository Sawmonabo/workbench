package cli

import (
	"fmt"

	"github.com/Sawmonabo/workbench/internal/machine"
	"github.com/Sawmonabo/workbench/internal/operation"
	"github.com/spf13/cobra"
)

// terminalDefaultCommand is the filter the WSL default-distro and
// terminal-adoption steps run on a copy of Windows Terminal's settings.json:
//
//	workbench terminal-default GUID [NAME]  standard input -> output
//	workbench terminal-default --current    standard input -> its defaultProfile
//	workbench terminal-default --lists      standard input -> its profiles and schemes
//	workbench terminal-default --normal     standard input -> its settings in one form
//
// With GUID, standard output is the exact new file, with only defaultProfile
// changed, and the same bytes when it already opens that profile, by its guid
// or by NAME, the profile's name, which a fragment may hold alone. With
// --current it is the defaultProfile as JSON text, or nothing when there is
// none. With --lists it is the file's profiles and color schemes as one JSON
// object (machine.TerminalLists), from which terminal-adoption keeps the ones
// it does not manage. With --normal it is the settings on one line that two
// files with the same settings share (machine.TerminalNormal), which is how
// terminal-adoption tells that the file already has the managed settings
// after Terminal wrote it again in its own layout. Like vscode-settings it is
// a plain filter: a refusal is a non-zero exit with one line on standard
// error, and the script leaves the file as it was.
func terminalDefaultCommand(o *options) *cobra.Command {
	var current, lists, normal bool
	cmd := &cobra.Command{
		Use:    "terminal-default [GUID [NAME]]",
		Short:  "The WSL apply steps pipe Windows Terminal's settings.json through this filter",
		Hidden: true,
		Args:   cobra.MaximumNArgs(2),
	}
	cmd.Flags().BoolVar(&current, "current", false, "Print the defaultProfile instead")
	cmd.Flags().BoolVar(&lists, "lists", false, "Print the profiles and color schemes instead")
	cmd.Flags().
		BoolVar(&normal, "normal", false, "Print the settings in one form instead, whatever the layout")
	cmd.RunE = func(cmd *cobra.Command, args []string) error {
		modes := 0
		for _, on := range []bool{current, lists, normal, len(args) > 0} {
			if on {
				modes++
			}
		}
		if modes != 1 {
			return o.filterFailure(cmd, operation.Fail(
				operation.ExitInvalid,
				"terminal_settings",
				"give one of a GUID, --current, --lists or --normal",
			), "")
		}
		const lead = "Windows Terminal settings.json was left unchanged: "
		existing, err := o.filterInput(cmd, "terminal_settings", lead)
		if err != nil {
			return err
		}
		if lists {
			text, err := machine.TerminalLists(existing)
			if err != nil {
				return o.filterFailure(cmd, err, lead)
			}
			_, err = cmd.OutOrStdout().Write(append(text, '\n'))
			return err
		}
		if normal {
			text, err := machine.TerminalNormal(existing)
			if err != nil {
				return o.filterFailure(cmd, err, lead)
			}
			_, err = cmd.OutOrStdout().Write(append(text, '\n'))
			return err
		}
		if current {
			value, err := machine.TerminalDefault(existing)
			if err != nil {
				return o.filterFailure(cmd, err, lead)
			}
			if value != "" {
				_, err = fmt.Fprintln(cmd.OutOrStdout(), value)
			}
			return err
		}
		name := ""
		if len(args) == 2 {
			name = args[1]
		}
		edited, err := machine.SetTerminalDefault(existing, args[0], name)
		if err != nil {
			return o.filterFailure(cmd, err, lead)
		}
		if _, err = cmd.OutOrStdout().Write(edited); err != nil {
			return o.filterFailure(cmd, err, "")
		}
		return nil
	}
	return cmd
}
