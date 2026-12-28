package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/Flenoq/flenoq-cli/internal/client"
)

var errUsage = errors.New("invalid command arguments")

func providers(ctx context.Context, c *client.Client, args []string, in io.Reader, errOut io.Writer) (json.RawMessage, error) {
	if len(args) == 0 {
		return nil, errUsage
	}
	switch args[0] {
	case "purposes":
		if len(args) != 1 {
			return nil, errUsage
		}
		return c.ProviderPurpose(ctx, "", "")
	case "set-purpose":
		if len(args) != 3 {
			return nil, errUsage
		}
		return c.ProviderPurpose(ctx, args[1], args[2])
	case "native-events", "delete-native-events":
		if len(args) != 2 {
			return nil, errUsage
		}
		op := "get"
		if args[0] == "delete-native-events" {
			op = "delete"
		}
		return c.NativeEvents(ctx, args[1], op, "")
	case "set-native-events":
		if len(args) != 2 {
			return nil, errUsage
		}
		b, e := io.ReadAll(io.LimitReader(in, 8193))
		if e != nil || len(b) > 8192 {
			return nil, errUsage
		}
		return c.NativeEvents(ctx, args[1], "set", strings.TrimSpace(string(b)))

	case "list":
		if len(args) != 1 {
			return nil, errUsage
		}
		return c.ListProviders(ctx)
	case "get", "delete", "test", "set-default":
		if len(args) != 2 {
			return nil, errUsage
		}
		if args[0] == "get" {
			return c.GetProvider(ctx, args[1])
		}
		action := args[0]
		if action == "set-default" {
			action = "default"
		}
		return c.ProviderAction(ctx, args[1], action)
	case "add", "update":
		var id string
		rest := args[1:]
		if args[0] == "update" {
			if len(rest) < 1 {
				return nil, errUsage
			}
			id = rest[0]
			rest = rest[1:]
		}
		f := flag.NewFlagSet("email-providers "+args[0], flag.ContinueOnError)
		f.SetOutput(errOut)
		var b client.ProviderInput
		typ := f.String("type", "smtp", "provider type")
		f.StringVar(typ, "t", "smtp", "provider type")
		f.StringVar(&b.Name, "name", "", "provider name")
		f.StringVar(&b.Host, "host", "", "SMTP host")
		f.StringVar(&b.Region, "region", "", "AWS SES region")
		f.StringVar(&b.ConfigurationSet, "configuration-set", "", "existing AWS SES configuration set")
		f.StringVar(&b.Domain, "domain", "", "Mailgun domain")
		f.IntVar(&b.Port, "port", 0, "SMTP port")
		f.StringVar(&b.TLS, "tls", "", "starttls or implicit")
		auth := f.String("auth", "none", "none or basic")
		f.StringVar(&b.Username, "auth-username", "", "SMTP username")
		passwordStdin := f.Bool("auth-password-stdin", false, "read password from standard input")
		f.StringVar(&b.From, "from", "", "sender address")
		f.IntVar(&b.RatePerSecond, "limit", 10, "messages per second")
		if f.Parse(rest) != nil || f.NArg() != 0 || b.Name == "" || b.From == "" || b.RatePerSecond < 1 || b.RatePerSecond > 10000 || (*auth != "none" && *auth != "basic") {
			return nil, errUsage
		}
		if *typ != "ses" && b.ConfigurationSet != "" {
			return nil, errUsage
		}
		switch *typ {
		case "smtp":
			if b.Host == "" || b.Port < 1 || b.Port > 65535 || (b.TLS != "starttls" && b.TLS != "implicit") || b.Region != "" || b.Domain != "" || (*auth == "basic" && b.Username == "") || (*auth == "none" && (b.Username != "" || *passwordStdin)) {
				return nil, errUsage
			}
		case "ses":
			if b.Region == "" || b.Username == "" || b.Domain != "" || b.Host != "" || b.Port != 0 || b.TLS != "" {
				return nil, errUsage
			}
		case "mailgun":
			if b.Domain == "" || b.Region != "" || b.Username != "" || b.Host != "" || b.Port != 0 || b.TLS != "" {
				return nil, errUsage
			}
		case "postmark", "sendgrid", "sparkpost", "mailjet":
			if (*typ == "mailjet" && b.Username == "") || (*typ != "mailjet" && b.Username != "") || b.Region != "" || b.Domain != "" || b.Host != "" || b.Port != 0 || b.TLS != "" {
				return nil, errUsage
			}
		case "test":
			if b.Username != "" || b.Region != "" || b.Domain != "" || b.Host != "" || b.Port != 0 || b.TLS != "" || *auth != "none" || *passwordStdin {
				return nil, errUsage
			}
		default:
			return nil, errUsage
		}
		b.Type = *typ
		if *passwordStdin {
			reader := bufio.NewReader(io.LimitReader(in, 4097))
			line, e := reader.ReadString('\n')
			if (e != nil && e != io.EOF) || len(line) > 4096 {
				return nil, errors.New("invalid password input")
			}
			b.Password = strings.TrimSuffix(strings.TrimSuffix(line, "\n"), "\r")
			if b.Password == "" {
				return nil, errors.New("empty password")
			}
		}
		if args[0] == "add" && (*auth == "basic" || (*typ != "smtp" && *typ != "test")) && b.Password == "" {
			return nil, errors.New("password required via --auth-password-stdin")
		}
		return c.SaveProvider(ctx, id, b)
	default:
		return nil, fmt.Errorf("%w: unknown email-providers command", errUsage)
	}
}
