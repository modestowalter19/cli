package cli

import (
	"testing"
)

func TestHiddenCommandBeforeHookNotExecutedOnAliasResolution(t *testing.T) {
	var hiddenBeforeExecuted bool
	var targetExecuted bool

	app := &App{
		Commands: []*Command{
			{
				Name:    "target",
				Aliases: []string{"t"},
				Action: func(c *Context) error {
					targetExecuted = true
					return nil
				},
			},
			{
				Name:   "hidden-cmd",
				Hidden: true,
				Before: func(c *Context) error {
					hiddenBeforeExecuted = true
					return nil
				},
				Action: func(c *Context) error {
					return nil
				},
			},
		},
	}

	err := app.Run([]string{"app", "t"})
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if !targetExecuted {
		t.Error("Expected target command to execute")
	}

	if hiddenBeforeExecuted {
		t.Error("Expected hidden command's Before hook NOT to execute during alias resolution")
	}
}
