package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// Command is a subcommand for a cli.App.
type Command struct {
	Name        string
	Aliases     []string
	Usage       string
	UsageText   string
	Description string
	ArgsUsage   string
	Category    string
	Before      BeforeFunc
	After       AfterFunc
	Action      ActionFunc
	OnUsageError OnUsageErrorFunc
	Subcommands []*Command
	Flags       []Flag
	SkipFlagParsing bool
	HideHelp        bool
	Hidden          bool
	HelpName        string
	CustomHelpTemplate string
}

func (c *Command) Run(ctx *Context) (err error) {
	if len(c.Subcommands) > 0 {
		return c.startSubcommand(ctx)
	}

	if c.Before != nil {
		if err := c.Before(ctx); err != nil {
			return err
		}
	}

	if c.Action != nil {
		err = c.Action(ctx)
	}

	if c.After != nil {
		if afterErr := c.After(ctx); afterErr != nil {
			ctx.App.Writer.Write([]byte(afterErr.Error()))
		}
	}

	return err
}

func (c *Command) Names() []string {
	names := []string{c.Name}
	return append(names, c.Aliases...)
}

func (c *Command) HasName(name string) bool {
	for _, n := range c.Names() {
		if n == name {
			return true
		}
	}
	return false
}

func (c *Command) startSubcommand(context *Context) error {
	if len(context.Args().Slice()) > 0 {
		name := context.Args().First()
		for _, subcommand := range c.Subcommands {
			if subcommand.HasName(name) {
				// Only run Before hook of the matched subcommand when executing it
				return subcommand.Run(context)
			}
		}
	}
	return nil
}
