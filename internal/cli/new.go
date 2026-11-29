package cli

import (
	"context"

	"github.com/ceilo-org/ceilo/internal/new"
)

type newCmd struct{}

func (*newCmd) Name() string       { return "new" }
func (*newCmd) Synopsis() string   { return "Initialize a new Ceilo project" }
func (*newCmd) Usage() string      { return "new <project-name>" }
func (*newCmd) SetFlags(fs *Flags) {}

func (c *newCmd) Execute(ctx context.Context, env Env, args []string) error {
	if len(args) != 1 {
		return usageErrorf("new", "new needs exactly one project name")
	}
	return new.New(new.Env{
		Name:    env.Name,
		Version: env.Version,
		Stdin:   env.Stdin,
		Stdout:  env.Stdout,
		Stderr:  env.Stderr,
	}, args[0])
}
