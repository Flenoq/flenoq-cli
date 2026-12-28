package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"sort"
	"strings"
	"text/tabwriter"
	"unicode"
)

// Value renders API data as readable text unless JSON was explicitly requested.
func Value(out io.Writer, value any, format string) int {
	b, err := json.Marshal(value)
	if err != nil {
		return 1
	}
	if format == "json" {
		if _, err = fmt.Fprintln(out, string(b)); err != nil {
			return 1
		}
		return 0
	}
	var data any
	decoder := json.NewDecoder(bytes.NewReader(b))
	decoder.UseNumber()
	if decoder.Decode(&data) != nil {
		return 1
	}
	if err = write(out, data, ""); err != nil {
		return 1
	}
	return 0
}

func label(s string) string {
	return strings.ToUpper(strings.ReplaceAll(scalar(s), "_", " "))
}

// Prevent API-provided values from injecting terminal control sequences.
func scalar(v any) string {
	if v == nil {
		return "-"
	}
	s := fmt.Sprint(v)
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			if r == '\n' || r == '\r' || r == '\t' {
				return ' '
			}
			return -1
		}
		return r
	}, s)
}

func simple(v any) bool {
	switch v.(type) {
	case map[string]any, []any:
		return false
	default:
		return true
	}
}

func keys(m map[string]any) []string {
	k := make([]string, 0, len(m))
	for key := range m {
		k = append(k, key)
	}
	sort.Strings(k)
	return k
}

func write(out io.Writer, data any, indent string) error {
	switch v := data.(type) {
	case map[string]any:
		if len(v) == 0 {
			_, err := fmt.Fprintln(out, indent+"-")
			return err
		}
		for _, k := range keys(v) {
			if simple(v[k]) {
				if _, err := fmt.Fprintf(out, "%s%s: %s\n", indent, label(k), scalar(v[k])); err != nil {
					return err
				}
			} else {
				if _, err := fmt.Fprintf(out, "%s%s:\n", indent, label(k)); err != nil {
					return err
				}
				if err := write(out, v[k], indent+"  "); err != nil {
					return err
				}
			}
		}
	case []any:
		if len(v) == 0 {
			_, err := fmt.Fprintln(out, indent+"No results.")
			return err
		}
		// Use a table for homogeneous records with scalar fields.
		columns := map[string]any{}
		table := true
		for _, item := range v {
			record, ok := item.(map[string]any)
			if !ok {
				table = false
				break
			}
			for k, value := range record {
				if !simple(value) {
					table = false
					break
				}
				columns[k] = nil
			}
		}
		if table && len(columns) > 0 {
			tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
			cols := keys(columns)
			fmt.Fprint(tw, indent)
			for i, k := range cols {
				if i > 0 {
					fmt.Fprint(tw, "\t")
				}
				fmt.Fprint(tw, label(k))
			}
			fmt.Fprintln(tw)
			for _, item := range v {
				record := item.(map[string]any)
				fmt.Fprint(tw, indent)
				for i, k := range cols {
					if i > 0 {
						fmt.Fprint(tw, "\t")
					}
					fmt.Fprint(tw, scalar(record[k]))
				}
				fmt.Fprintln(tw)
			}
			return tw.Flush()
		}
		for i, item := range v {
			if !simple(item) {
				if _, err := fmt.Fprintf(out, "%s[%d]\n", indent, i+1); err != nil {
					return err
				}
				if err := write(out, item, indent+"  "); err != nil {
					return err
				}
			} else if _, err := fmt.Fprintf(out, "%s- %s\n", indent, scalar(item)); err != nil {
				return err
			}
		}
	default:
		_, err := fmt.Fprintln(out, indent+scalar(v))
		return err
	}
	return nil
}

// Status has a stable, compact presentation independent of API field order.
func Status(out io.Writer, raw json.RawMessage, format string) int {
	if format == "json" {
		return Value(out, raw, format)
	}
	var checks map[string]struct {
		HTTPStatus int  `json:"http_status"`
		OK         bool `json:"ok"`
	}
	if json.Unmarshal(raw, &checks) != nil {
		return 1
	}
	tw := tabwriter.NewWriter(out, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "CHECK\tSTATUS\tHTTP")
	for _, name := range []string{"live", "ready"} {
		check, ok := checks[name]
		state := "UNKNOWN"
		if ok && check.OK {
			state = "OK"
		} else if ok {
			state = "FAILED"
		}
		code := "-"
		if ok && check.HTTPStatus > 0 {
			code = fmt.Sprint(check.HTTPStatus)
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\n", strings.ToUpper(name), state, code)
	}
	if tw.Flush() != nil {
		return 1
	}
	return 0
}
