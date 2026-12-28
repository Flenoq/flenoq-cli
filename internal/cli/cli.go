package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"time"

	"github.com/Flenoq/flenoq-cli/internal/client"
	"github.com/Flenoq/flenoq-cli/internal/render"
)

func Run(args []string, in io.Reader, out, errOut io.Writer) int {
	return RunWithConfig(args, in, out, errOut, client.Env(), false)
}
func RunWithConfig(args []string, in io.Reader, out, errOut io.Writer, cfg client.Config, locked bool) int {
	return RunWithConfigFormat(args, in, out, errOut, cfg, locked, "table")
}

func RunWithConfigFormat(args []string, in io.Reader, out, errOut io.Writer, cfg client.Config, locked bool, format string) int {
	original := cfg
	flags := flag.NewFlagSet("flenoq", flag.ContinueOnError)
	flags.SetOutput(errOut)
	flags.StringVar(&format, "o", format, "output format: table or json")
	flags.StringVar(&format, "output", format, "output format: table or json")
	flags.StringVar(&cfg.URL, "api-url", cfg.URL, "API base URL")
	flags.StringVar(&cfg.Tenant, "tenant", cfg.Tenant, "tenant UUID")
	flags.StringVar(&cfg.Workspace, "workspace", cfg.Workspace, "workspace UUID")
	flags.StringVar(&cfg.CAFile, "ca-file", cfg.CAFile, "additional trusted CA PEM")
	flags.Usage = func() {
		fmt.Fprintln(errOut, "Usage: flenoq [flags] status | test-mode | messages list [--status STATUS] [--cursor CURSOR] [--notification KEY] [--origin transactional|other] | messages get UUID | messages retry UUID | templates list [--cursor UUID] | templates get UUID | senders <list|add|verify|delete|policy|set-policy|brand|set-brand> | assets <list|upload|url|move|delete> | blocks <list|get|put> | notifications <list|get|put> | templates create/update/render | delivery <settings|set-settings|metrics|domain|set-domain|verify-domain|delete-domain|message MESSAGE_UUID|consent CONTACT_UUID|get-ses PROVIDER_UUID|set-ses PROVIDER_UUID|delete-ses PROVIDER_UUID> | events <create|list CONTACT_UUID> | campaigns <list|get|create|update|preview|schedule|pause|resume|cancel|finalize|retry|report|test> | segments <list|get|create|update|delete|preview|members> | diagnostics list [--type TYPE] [--status STATUS] | contacts <list|get|upsert|delete|timeline|subscriptions|validate|import|export|lists|save-list|delete-list|subscribe> | config email-providers <list|get|add|update|delete|test|set-default> | messages send [--provider NAME] --idempotency-key KEY < message.json")
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if format != "table" && format != "json" {
		fmt.Fprintln(errOut, "output must be table or json")
		return 2
	}
	if locked && (cfg.URL != original.URL || cfg.Tenant != original.Tenant || cfg.Workspace != original.Workspace) {
		fmt.Fprintln(errOut, "profile target cannot be overridden; use a different profile")
		return 2
	}
	a := flags.Args()
	if len(a) == 0 {
		flags.Usage()
		return 2
	}
	api, err := client.New(cfg)
	if err != nil {
		fmt.Fprintln(errOut, err)
		return 2
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Second)
	defer cancel()
	var result json.RawMessage
	switch {
	case len(a) == 1 && a[0] == "status":
		result, err = api.Status(ctx)
	case len(a) == 1 && a[0] == "test-mode":
		result, err = api.TestMode(ctx)
	case len(a) >= 2 && a[0] == "messages" && a[1] == "list":
		f := flag.NewFlagSet("list", flag.ContinueOnError)
		f.SetOutput(errOut)
		cursor := f.String("cursor", "", "pagination cursor")
		status := f.String("status", "", "message status")
		notification := f.String("notification", "", "transactional notification key")
		origin := f.String("origin", "", "transactional or other")
		if f.Parse(a[2:]) != nil || f.NArg() != 0 {
			return 2
		}
		result, err = api.ListMessagesFiltered(ctx, *cursor, *status, *notification, *origin)
	case len(a) == 3 && a[0] == "messages" && a[1] == "get":
		result, err = api.GetMessage(ctx, a[2])
	case len(a) == 3 && a[0] == "messages" && a[1] == "retry":
		result, err = api.RetryMessage(ctx, a[2])
	case a[0] == "blocks":
		result, err = blockCommand(ctx, api, a[1:], in, errOut)
	case a[0] == "notifications":
		result, err = notificationCommand(ctx, api, a[1:], in)
	case len(a) >= 2 && a[0] == "templates" && a[1] == "list":
		f := flag.NewFlagSet("templates list", flag.ContinueOnError)
		f.SetOutput(errOut)
		cursor := f.String("cursor", "", "template pagination cursor")
		if f.Parse(a[2:]) != nil || f.NArg() != 0 {
			return 2
		}
		result, err = api.ListTemplates(ctx, *cursor)
	case len(a) == 3 && a[0] == "templates" && a[1] == "get":
		result, err = api.GetTemplate(ctx, a[2])
	case len(a) >= 2 && a[0] == "templates" && (a[1] == "create" || a[1] == "update" || a[1] == "render"):
		result, err = templateCommand(ctx, api, a[1:], errOut)
	case len(a) == 2 && a[0] == "contacts" && a[1] == "export":
		if err := api.ExportContacts(ctx, out); err != nil {
			fmt.Fprintln(errOut, err)
			return 1
		}
		return 0
	case len(a) >= 2 && a[0] == "contacts" && (a[1] == "import" || a[1] == "validate"):
		fs := flag.NewFlagSet("contacts "+a[1], flag.ContinueOnError)
		fs.SetOutput(errOut)
		key := fs.String("idempotency-key", "", "stable import key for retries")
		if fs.Parse(a[2:]) != nil || fs.NArg() != 0 || (a[1] == "validate" && *key != "") {
			return 2
		}
		data, e := io.ReadAll(io.LimitReader(in, (1<<20)+1))
		if e != nil || len(data) > 1<<20 {
			fmt.Fprintln(errOut, "invalid CSV size")
			return 2
		}
		if a[1] == "validate" {
			result, err = api.ImportContactsWithProgress(ctx, data, true, nil)
		} else {
			result, err = api.ImportContactsWithKey(ctx, data, false, *key, func(done, total int) {
				fmt.Fprintf(errOut, "Import progress: %d/%d\n", done, total)
			})
		}
	case a[0] == "delivery":
		result, err = deliveryCommand(ctx, api, a[1:], in)
	case a[0] == "campaigns":
		result, err = campaignCommand(ctx, api, a, in, errOut)
	case a[0] == "events" || a[0] == "segments":
		result, err = segmentCommand(ctx, api, a, in, errOut)
	case a[0] == "audit":
		result, err = auditCommand(ctx, api, a[1:], errOut)
	case a[0] == "diagnostics":
		result, err = diagnosticsCommand(ctx, api, a[1:], errOut)
	case a[0] == "retention":
		result, err = retentionCommand(ctx, api, a[1:], errOut)
	case a[0] == "integrations":
		result, err = integrationCommand(ctx, api, a[1:], in)
	case a[0] == "webhooks":
		result, err = webhookCommand(ctx, api, a[1:], in, errOut)
	case a[0] == "automations":
		result, err = automationCommand(ctx, api, a[1:], in, errOut)
	case a[0] == "web-analytics":
		result, err = webAnalyticsCommand(ctx, api, a[1:], in, errOut)
	case a[0] == "senders":
		result, err = senderCommand(ctx, api, a[1:], errOut)
	case a[0] == "assets":
		result, err = assetCommand(ctx, api, a[1:], errOut)
	case a[0] == "contacts":
		result, err = contactCommand(ctx, api, a[1:], in, errOut)
	case len(a) >= 2 && a[0] == "config" && a[1] == "campaign-data-sources":
		result, err = campaignDataSourceCommand(ctx, api, a[2:], in)
	case len(a) >= 2 && a[0] == "config" && a[1] == "email-providers":
		result, err = providers(ctx, api, a[2:], in, errOut)
	case len(a) >= 2 && a[0] == "messages" && (a[1] == "send" || a[1] == "test"):
		f := flag.NewFlagSet(a[1], flag.ContinueOnError)
		f.SetOutput(errOut)
		tracking := f.Bool("tracking", false, "request tracking subject to workspace and contact consent")
		webVersion := f.Bool("web-version", false, "include a web version link if enabled for the workspace")
		key := f.String("idempotency-key", "", "stable idempotency key (reuse on retries)")
		provider := f.String("provider", "", "outbound provider name (default: transactional provider)")
		to := f.String("to", "", "recipient address")
		locale := f.String("locale", "", "translation locale")
		notification := f.String("notification", "", "notification key")
		version := f.String("template-version", "", "immutable template version UUID")
		var vars variables
		f.Var(&vars, "var", "template variable KEY=VALUE (repeatable)")
		contactID := f.String("contact-id", "", "contact UUID for explicit enrichment")
		var contactFields variables
		f.Var(&contactFields, "contact-field", "template variable=contact field (repeatable)")
		if f.Parse(a[2:]) != nil || f.NArg() != 0 || *key == "" {
			fmt.Fprintln(errOut, "--idempotency-key is required")
			return 2
		}
		var body client.SendRequest
		if *to != "" || *version != "" || *notification != "" || len(vars) > 0 {
			if *to == "" || (*version == "") == (*notification == "") {
				fmt.Fprintln(errOut, "--to and exactly one of --template-version or --notification required")
				return 2
			}
			body = client.SendRequest{To: *to, TemplateVersion: *version, Notification: *notification, Variables: vars, Tracking: *tracking, Locale: *locale, WebVersion: *webVersion}
		} else {
			data, e := io.ReadAll(io.LimitReader(in, (2<<20)+1))
			if e != nil || len(data) > 2<<20 {
				fmt.Fprintln(errOut, "invalid input size")
				return 2
			}
			d := json.NewDecoder(bytes.NewReader(data))
			d.DisallowUnknownFields()
			if d.Decode(&body) != nil || d.Decode(&struct{}{}) != io.EOF {
				fmt.Fprintln(errOut, "invalid message JSON")
				return 2
			}
		}
		if *provider != "" {
			if body.Provider != "" {
				fmt.Fprintln(errOut, "do not duplicate provider in JSON and flags")
				return 2
			}
			body.Provider = *provider
		}
		if *contactID != "" || len(contactFields) > 0 {
			if *contactID == "" || len(contactFields) == 0 || body.ContactEnrichment != nil {
				fmt.Fprintln(errOut, "--contact-id and --contact-field required together; do not duplicate JSON enrichment")
				return 2
			}
			body.ContactEnrichment = &client.ContactEnrichment{ContactID: *contactID, Fields: contactFields}
		}
		if *tracking {
			body.Tracking = true
		}
		if *webVersion {
			body.WebVersion = true
		}
		if *locale != "" {
			body.Locale = *locale
		}
		if a[1] == "test" {
			result, err = api.SendTest(ctx, *key, body)
		} else {
			result, err = api.Send(ctx, *key, body)
		}
	default:
		flags.Usage()
		return 2
	}
	if err != nil {
		fmt.Fprintln(errOut, err)
		if errors.Is(err, errUsage) {
			return 2
		}
		return 1
	}
	var code int
	if len(a) == 1 && a[0] == "status" {
		code = render.Status(out, result, format)
	} else {
		code = render.Value(out, result, format)
	}
	if code != 0 {
		return code
	}
	if len(a) == 1 && a[0] == "status" && !client.HealthyStatus(result) {
		return 1
	}
	return 0
}
