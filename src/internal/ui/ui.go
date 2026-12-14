// Package ui contains the styles and the prompts that the CLI uses.
package ui

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/huh/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/lipgloss/table"
)

var (
	headerStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("212"))
	stepStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("39"))
	successStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	failureStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("196"))
	warningStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("214"))
	mutedStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("245"))
	borderStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
)

// Header shows the start of a section, such as a group of steps.
func Header(text string) {
	fmt.Println()
	fmt.Println(headerStyle.Render("▸ " + text))
}

// Step shows a step that starts now.
func Step(text string) {
	fmt.Println(stepStyle.Render("→ " + text))
}

// Success shows a step that completed.
func Success(text string) {
	fmt.Println(successStyle.Render("✓ " + text))
}

// Failure shows a step that did not complete.
func Failure(text string) {
	fmt.Println(failureStyle.Render("✗ " + text))
}

// Warning shows a message that the user must read.
func Warning(text string) {
	fmt.Println(warningStyle.Render("! " + text))
}

// Muted shows a message of low importance, such as a skipped step.
func Muted(text string) {
	fmt.Println(mutedStyle.Render("· " + text))
}

// Output shows the output of a command, with an indent.
func Output(text string) {
	text = strings.TrimRight(text, "\n")
	if text == "" {
		return
	}
	fmt.Println(mutedStyle.PaddingLeft(4).Render(text))
}

// Error shows an error on the standard error stream.
func Error(text string) {
	fmt.Fprintln(os.Stderr, failureStyle.Render("✗ "+text))
}

// Summary shows a table with one row for each item.
func Summary(headers []string, rows [][]string) {
	t := table.New().
		Border(lipgloss.RoundedBorder()).
		BorderStyle(borderStyle).
		Headers(headers...).
		Rows(rows...)
	fmt.Println()
	fmt.Println(t)
}

// Option is one item in a list that the user can select.
type Option struct {
	Label string
	Value string
}

// Confirm asks the user a yes or no question.
func Confirm(title, description, affirmative, negative string) bool {
	var ok bool
	err := huh.NewConfirm().
		Title(title).
		Description(description).
		Affirmative(affirmative).
		Negative(negative).
		Value(&ok).
		Run()
	exitIfAborted(err)
	return ok && err == nil
}

// Select asks the user to select one value.
func Select(title string, values []string) (string, error) {
	var value string
	err := huh.NewSelect[string]().
		Title(title).
		Options(huh.NewOptions(values...)...).
		Value(&value).
		Run()
	exitIfAborted(err)
	return value, err
}

// MultiSelect asks the user to select zero or more values. All values are selected at the start.
func MultiSelect(title string, options []Option) ([]string, error) {
	huhOptions := make([]huh.Option[string], len(options))
	for i, option := range options {
		huhOptions[i] = huh.NewOption(option.Label, option.Value).Selected(true)
	}

	var values []string
	err := huh.NewMultiSelect[string]().
		Title(title).
		Description("Use space to select or clear an item. Use enter to continue.").
		Options(huhOptions...).
		Value(&values).
		Run()
	exitIfAborted(err)
	return values, err
}

// Spin shows a spinner while the action runs.
func Spin(title string, action func() error) error {
	var actionErr error
	err := spinner.New().
		Title(title).
		Action(func() { actionErr = action() }).
		Run()
	if err != nil {
		return err
	}
	return actionErr
}

// exitIfAborted stops the CLI when the user cancels a prompt (for example, with Ctrl+C).
// This stops all of the remaining steps, not only the current prompt.
func exitIfAborted(err error) {
	if errors.Is(err, huh.ErrUserAborted) {
		Error("Aborted")
		os.Exit(130)
	}
}
