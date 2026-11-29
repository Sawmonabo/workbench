package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
	"github.com/spf13/cobra"

	"github.com/Sawmonabo/workbench/internal/display"
	"github.com/Sawmonabo/workbench/internal/operation"
	"github.com/Sawmonabo/workbench/internal/project"
)

// interactive reports whether this run may prompt at all.
func (o *options) interactive() bool { return !o.nonInteractive && !o.json }

// prompted is a plan a Yes/No prompt showed and the answer it got, which the
// run's result does not say again (see settlePrompt).
type prompted struct {
	plan     operation.Plan
	approved bool
}

// settlePrompt keeps a run's result from saying again what its Yes/No prompt
// showed: the plan's warnings and recovery limits go, and so does a
// component's plan. A plan not approved there ends the run as a No in the
// apply checklist ends it, with the refusal alone: no component marked done.
// JSON and unattended runs never prompt, and --approve-plan at a terminal
// approves by digest without showing the plan, so they keep all of it.
func settlePrompt(result *operation.Result, shown prompted) {
	notes := append(
		slices.Clone(shown.plan.Warnings),
		operation.WarnAll(shown.plan.RecoveryLimits...)...)
	result.Warnings = slices.DeleteFunc(result.Warnings, func(warning operation.Warning) bool {
		return slices.ContainsFunc(notes, func(note operation.Warning) bool {
			return sameNote(warning.Message, warning.Body, note.Message, note.Body)
		})
	})
	if !shown.approved {
		result.Results = nil
		return
	}
	for i := range result.Results {
		switch result.Results[i].Details.(type) {
		case operation.Plan, *project.Proposal:
			result.Results[i].Details = nil
		}
	}
}

// sameNote reports two headlines with their bodies that say the same: a
// plan's note, a warning or an error.
func sameNote(message string, body operation.Body, other string, otherBody operation.Body) bool {
	return message == other && slices.Equal(body.Lines, otherBody.Lines) &&
		slices.Equal(body.Fix, otherBody.Fix) && slices.Equal(body.Next, otherBody.Next)
}

// agentRefused is the refusal that keeps a coding agent's run from prompting
// or applying unasked, with fix what it runs instead.
func agentRefused(fix ...operation.Part) error {
	return operation.Fail(operation.ExitBlocked, "consent", "An agent runs this", fix...)
}

// openTerminal opens the controlling terminal for a prompt. A run without one,
// one with no standard stream on a terminal (see [operation.AtTerminal]), or
// one by an agent, never approves or chooses anything, and is refused with
// fix, the run's new plan commands (see [replan]).
func openTerminal(fix ...operation.Part) (*os.File, error) {
	if operation.AgentSession() {
		return nil, agentRefused(fix...)
	}
	if operation.AtTerminal() {
		if terminal, err := operation.OpenTerminal(); err == nil {
			return terminal, nil
		}
	}
	return nil, operation.Fail(
		operation.ExitBlocked,
		"consent",
		"No terminal is available",
		fix...,
	)
}

// hasTerminal reports whether a person is at a terminal this run can ask on, as
// [openTerminal] would open it, without keeping it.
func hasTerminal() bool {
	terminal, err := openTerminal()
	if err != nil {
		return false
	}
	_ = terminal.Close()
	return true
}

// ask runs one huh field on the terminal and reports whether it was answered;
// esc or ctrl+c leaves it unanswered. A signal that ends ctx ends the prompt
// with ctx's error. On a terminal that cannot redraw (TERM=dumb) huh asks in
// plain lines, with a read that ctx does not end, so ask stops waiting for it
// when ctx ends. The drawn prompt ends with ctx by itself and is waited for,
// as it puts the terminal back as it was.
func ask(ctx context.Context, terminal *os.File, field huh.Field) (bool, error) {
	keys := huh.NewDefaultKeyMap()
	keys.Quit = key.NewBinding(key.WithKeys("esc", "ctrl+c"), key.WithHelp("esc", "cancel"))
	plain := os.Getenv("TERM") == "dumb"
	form := huh.NewForm(huh.NewGroup(field)).
		WithKeyMap(keys).
		WithInput(terminal).
		WithOutput(terminal).
		WithAccessible(plain)
	done := make(chan error, 1)
	go func() { done <- form.RunWithContext(ctx) }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		if !plain {
			err = <-done
		}
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if errors.Is(err, huh.ErrUserAborted) {
		return false, nil
	}
	return err == nil, err
}

// promptFailure is the error for a prompt that did not finish: ctx's own when
// a signal ended it, so the run exits as interrupted with nothing written,
// otherwise a refusal for lack of a complete answer, with parts its body.
func promptFailure(
	ctx context.Context,
	category, message string,
	parts ...operation.Part,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return operation.Fail(operation.ExitBlocked, category, message, parts...)
}

// confirmPlan shows the plan on the controlling terminal and asks Yes or No;
// No is the default, so Enter alone approves nothing. A run that cannot ask
// is refused with replan, its new plan commands. Once the plan is shown, o
// keeps it and the answer for the result (see settlePrompt).
func (o *options) confirmPlan(
	ctx context.Context,
	plan operation.Plan,
	digest string,
	replan []operation.Part,
) (bool, error) {
	terminal, err := openTerminal(replan...)
	if err != nil {
		return false, err
	}
	defer func() { _ = terminal.Close() }()
	if err := writePlan(terminal, plan); err != nil {
		return false, err
	}
	o.prompted = &prompted{plan: plan}
	if _, err := fmt.Fprintf(terminal, "\nPlan digest: %s\n\n", digest); err != nil {
		return false, err
	}
	approved := false
	answered, err := ask(ctx, terminal, huh.NewConfirm().
		Title("Approve this exact plan?").
		Affirmative("Yes").
		Negative("No").
		Value(&approved))
	if err != nil {
		return false, promptFailure(ctx, "consent", "No complete approval was received")
	}
	approved = answered && approved
	o.prompted.approved = approved
	// huh clears the prompt once answered; leave the answer on screen.
	answer := "No"
	if approved {
		answer = "Yes"
	}
	_, _ = fmt.Fprintln(terminal, "Approve this exact plan? "+answer)
	return approved, nil
}

// choosePlan shows the live plan on the controlling terminal: the files and
// the effects with the plan's checks as defaults. `a` approves exactly that
// selection; q, esc or ctrl+c approves nothing. The list is dismissed by
// leaving the alternate screen, and when approved its final frame is printed
// once, with nothing blank below it. The names that come back are the effects
// the owner left checked; the caller re-gates the plan from them.
func choosePlan(
	ctx context.Context,
	plan operation.Plan,
	verbose bool,
	replan []operation.Part,
) ([]string, bool, error) {
	terminal, err := openTerminal(replan...)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = terminal.Close() }()
	final, err := runFullScreen(ctx, newChecklist(plan, verbose), terminal, terminal)
	if err != nil {
		return nil, false, promptFailure(ctx, "consent", "No complete approval was received")
	}
	list, ok := final.(*checklistModel)
	if !ok {
		return nil, false, nil
	}
	if !list.approved {
		// Nothing was chosen: no frame of toggled boxes that reads as a plan.
		return nil, false, nil
	}
	if err := printPlanView(
		terminal,
		list.plan,
		planView{Interactive: true, Done: true},
	); err != nil {
		return nil, false, err
	}
	return list.checkedNames(), true, nil
}

// checkpointChoice returns --checkpoint or, at a terminal, the checkpoint the
// user picks. Otherwise it lists the checkpoints under name and asks for
// --checkpoint.
func (o *options) checkpointChoice(
	cmd *cobra.Command,
	c operation.Context,
	result *operation.Result,
	name string,
) (string, error) {
	if id, _ := cmd.Flags().GetString("checkpoint"); id != "" {
		return id, nil
	}
	checkpoints, err := operation.ListCheckpoints(c)
	if err != nil {
		return "", err
	}
	if len(checkpoints) == 0 {
		return "", operation.Fail(
			operation.ExitBlocked,
			"selection",
			"No checkpoints are saved here",
		)
	}
	if o.interactive() {
		if terminal, openErr := openTerminal(); openErr == nil {
			defer func() { _ = terminal.Close() }()
			return chooseCheckpoint(cmd.Context(), terminal, checkpoints)
		}
	}
	result.Results = append(result.Results, operation.Component{
		Name:    name,
		Status:  operation.StatusComplete,
		Details: checkpoints,
	})
	return "", operation.Fail(
		operation.ExitBlocked,
		"selection",
		"Choose a checkpoint ID from this list with --checkpoint",
	)
}

// chooseCheckpoint asks which checkpoint to restore, newest first.
func chooseCheckpoint(
	ctx context.Context,
	terminal *os.File,
	checkpoints []operation.CheckpointSummary,
) (string, error) {
	options := make([]huh.Option[string], 0, len(checkpoints))
	for _, checkpoint := range slices.Backward(checkpoints) {
		options = append(options, huh.NewOption(checkpointLabel(checkpoint), checkpoint.ID))
	}
	var id string
	answered, err := ask(ctx, terminal, huh.NewSelect[string]().
		Title("Restore which checkpoint?").
		Options(options...).
		Value(&id))
	if err != nil || !answered {
		return "", promptFailure(
			ctx,
			"selection",
			"No checkpoint was chosen",
			operation.Changed("nothing restored"),
		)
	}
	return id, nil
}

// writeCheckpoints prints one checkpoint per line, newest first, with the ID
// that --checkpoint takes.
func writeCheckpoints(w io.Writer, checkpoints []operation.CheckpointSummary) error {
	rows := make([][]string, 0, len(checkpoints))
	for _, checkpoint := range slices.Backward(checkpoints) {
		rows = append(rows, []string{checkpoint.ID, checkpointLabel(checkpoint)})
	}
	var b strings.Builder
	writeTable(&b, terminalWidth(w), 4, tableSpec{Cols: []column{{}, {Clip: true}}, Rows: rows})
	_, err := lipgloss.Fprint(w, b.String())
	return err
}

// checkpointLabel names when a checkpoint was saved and what restoring it
// does: a forward checkpoint undoes its apply, its recovery pair redoes it.
func checkpointLabel(checkpoint operation.CheckpointSummary) string {
	label := checkpoint.Created.Local().Format(display.DayTime) + "  "
	if checkpoint.Recovery {
		label += "redo the apply of " + sourceName(checkpoint.Before)
	} else {
		label += "undo the apply of " + sourceName(checkpoint.Applied)
	}
	if checkpoint.Status == operation.JournalRunning ||
		checkpoint.Status == operation.JournalPartial {
		label += " (did not finish)"
	}
	return label
}

// sourceName names a configuration source for people.
func sourceName(source *operation.SourceIdentity) string {
	switch {
	case source == nil:
		return "nothing"
	case source.Release == "developer":
		return "developer checkout " + shortDigest(source.ContentDigest)
	case len(project.PolicyIDs(source.Release)) == 1:
		return "project policy " + source.Release
	case project.PolicyIDs(source.Release) != nil:
		return "project policies " + strings.Join(project.PolicyIDs(source.Release), " and ")
	default:
		return "release " + source.Release
	}
}
