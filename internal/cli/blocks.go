package cli

import (
	"context"
	"encoding/json"
	"flag"
	"github.com/Flenoq/flenoq-cli/internal/client"
	"io"
	"os"
)

func blockCommand(ctx context.Context, c *client.Client, args []string, in io.Reader, errOut io.Writer) (json.RawMessage, error) {
	if len(args) == 1 && args[0] == "list" {
		return c.Blocks(ctx, "", 0, nil)
	}
	if len(args) < 2 {
		return nil, errUsage
	}
	op, key := args[0], args[1]
	f := flag.NewFlagSet("blocks "+op, flag.ContinueOnError)
	f.SetOutput(errOut)
	switch op {
	case "get":
		v := f.Int("version", 0, "immutable block version (default latest)")
		if f.Parse(args[2:]) != nil || f.NArg() != 0 || *v < 0 {
			return nil, errUsage
		}
		return c.Blocks(ctx, key, *v, nil)
	case "put":
		path := f.String("mjml-file", "", "MJML body fragment file; stdin if omitted")
		if f.Parse(args[2:]) != nil || f.NArg() != 0 {
			return nil, errUsage
		}
		reader := in
		if *path != "" {
			file, e := os.Open(*path)
			if e != nil {
				return nil, e
			}
			defer file.Close()
			reader = file
		}
		b, e := io.ReadAll(io.LimitReader(reader, (128<<10)+1))
		if e != nil || len(b) == 0 || len(b) > 128<<10 {
			return nil, errUsage
		}
		return c.Blocks(ctx, key, 0, &client.BlockInput{MJML: string(b)})
	}
	return nil, errUsage
}
