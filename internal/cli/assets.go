package cli

import (
	"context"
	"encoding/json"
	"flag"
	"io"
	"os"
	"path/filepath"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

func assetCommand(ctx context.Context, c *client.Client, args []string, errOut io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	op := args[0]
	if op == "list" && len(args) == 1 {
		return c.Assets(ctx, op, "", "", "")
	}
	if (op == "url" || op == "delete") && len(args) == 2 {
		return c.Assets(ctx, op, args[1], "", "")
	}
	f := flag.NewFlagSet("assets "+op, flag.ContinueOnError)
	f.SetOutput(errOut)
	name := f.String("name", "", "asset name")
	folder := f.String("folder", "", "logical folder")
	switch op {
	case "move":
		if len(args) < 2 || f.Parse(args[2:]) != nil || f.NArg() != 0 || *name == "" {
			return nil, errUsage
		}
		return c.Assets(ctx, op, args[1], *name, *folder)
	case "upload":
		file := f.String("file", "", "local file")
		if f.Parse(args[1:]) != nil || f.NArg() != 0 || *file == "" {
			return nil, errUsage
		}
		h, e := os.Open(*file)
		if e != nil {
			return nil, e
		}
		defer h.Close()
		b, e := io.ReadAll(io.LimitReader(h, (10<<20)+1))
		if e != nil || len(b) > 10<<20 {
			return nil, errUsage
		}
		if *name == "" {
			*name = filepath.Base(*file)
		}
		return c.UploadAsset(ctx, *name, *folder, b)
	}
	return nil, errUsage
}
