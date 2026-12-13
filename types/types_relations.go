package types

import (
	"fmt"
	"sort"
	"strings"
)

// The relations column of cmd-line-options.csv says which options may or may not be used together.
// A row may carry several rules separated by '|'; the option names inside one rule are separated by
// '+'. Each rule sits on the row of the option it is about:
//
//	one-of:<group>        at most one option of the group may be given (every member carries the group)
//	requires:a+b          this option is valid only if a and b are given
//	excludes:a+b          this option may not be given with a or b
//	required-unless:a+b   this option must be given unless a or b is given
//	requires-any:a+b      this option is valid only if at least one of a or b is given
//
// On a command's own row, one-of:<group>+name+... brings global options (which have no rows of their
// own) into the group. Rules may name the global options listed in relationGlobals. The crud options
// of a command count as one member of any group they are in, so --delete --remove is one job.
//
// goMaker turns the rules into a checkRelations function in the command's validate.go; chifra checks
// them in pkg/validate (CheckRelations), before the command's own validation.

// relationRules lists the rules built so far. Others (exactly-one, together) are
// described in the design but refused here until a command needs them.
var relationRules = map[string]bool{
	"one-of":          true,
	"requires":        true,
	"excludes":        true,
	"required-unless": true,
	"requires-any":    true,
}

// relationGlobals maps the global options a rule may name to their field in the options struct.
var relationGlobals = map[string]string{
	"cache":     "Globals.Cache",
	"decache":   "Globals.Decache",
	"ether":     "Globals.Ether",
	"wei":       "Globals.Wei",
	"verbose":   "Globals.Verbose",
	"no_header": "Globals.NoHeader",
}

// Relation is one rule read from the relations column.
type Relation struct {
	Rule   string   // one-of, requires, excludes, required-unless, or requires-any
	Option string   // the option the rule is on, or "" for the command's own row
	Group  string   // for one-of only
	Others []string // the options the rule names
}

// parseRelations reads one row's relations entry. owner is the row's option ("" for the command row).
func parseRelations(owner, field string) ([]Relation, error) {
	field = strings.TrimSpace(field)
	if field == "" {
		return nil, nil
	}
	ret := []Relation{}
	for _, entry := range strings.Split(field, "|") {
		entry = strings.TrimSpace(entry)
		rule, rest, found := strings.Cut(entry, ":")
		if !found || rest == "" {
			return nil, fmt.Errorf("relation %q has no ':' or nothing after it", entry)
		}
		if !relationRules[rule] {
			return nil, fmt.Errorf("relation %q: unknown or not yet built rule %q", entry, rule)
		}
		names := strings.Split(rest, "+")
		for i := range names {
			names[i] = strings.TrimSpace(names[i])
			if names[i] == "" {
				return nil, fmt.Errorf("relation %q has an empty option name", entry)
			}
		}
		r := Relation{Rule: rule, Option: owner}
		if rule == "one-of" {
			r.Group = names[0]
			r.Others = names[1:]
			if owner != "" && len(r.Others) > 0 {
				return nil, fmt.Errorf("relation %q: only the command row may add options to a group", entry)
			}
		} else {
			if owner == "" {
				return nil, fmt.Errorf("relation %q: only one-of may be used on the command row", entry)
			}
			r.Others = names
		}
		ret = append(ret, r)
	}
	return ret, nil
}

// AllRelations returns every rule of the command, the command row's first, then in option order.
func (c *Command) AllRelations() ([]Relation, error) {
	ret, err := parseRelations("", c.Relations)
	if err != nil {
		return nil, fmt.Errorf("command %s: %w", c.Route, err)
	}
	for _, op := range c.Options {
		rels, err := parseRelations(op.LongName, op.Relations)
		if err != nil {
			return nil, fmt.Errorf("command %s, option %s: %w", c.Route, op.LongName, err)
		}
		ret = append(ret, rels...)
	}
	return ret, nil
}

// HasRelations returns true if any of the command's rows carry a relation.
func (c *Command) HasRelations() bool {
	if strings.TrimSpace(c.Relations) != "" {
		return true
	}
	for _, op := range c.Options {
		if strings.TrimSpace(op.Relations) != "" {
			return true
		}
	}
	return false
}

// relationOption finds the command's own option with the given long name.
func (c *Command) relationOption(name string) *Option {
	for i := range c.Options {
		if c.Options[i].LongName == name {
			return &c.Options[i]
		}
	}
	return nil
}

// relationGivenExpr returns the Go expression that is true when the named option was given.
func (c *Command) relationGivenExpr(name string) (string, error) {
	if field, ok := relationGlobals[name]; ok {
		return "opts." + field, nil
	}
	op := c.relationOption(name)
	if op == nil {
		return "", fmt.Errorf("command %s: relation names unknown option %q", c.Route, name)
	}
	field := "opts." + op.GoName
	switch {
	case op.IsArray():
		return "len(" + field + ") > 0", nil
	case op.IsBool():
		return field, nil
	case op.IsStringLike():
		return field + ` != "` + op.DefVal + `"`, nil
	case op.GoOptionsType == "uint64" || op.GoOptionsType == "float64" || op.GoOptionsType == "base.Blknum":
		def := op.DefVal
		if def == "" {
			def = "0"
		}
		return field + " != " + def, nil
	}
	return "", fmt.Errorf("command %s: relation names option %q of a type the rules do not handle (%s)", c.Route, name, op.DataType)
}

// relationDisplay is how the named option appears in error messages.
func (c *Command) relationDisplay(name string) string {
	if op := c.relationOption(name); op != nil && op.IsPositional() {
		return name
	}
	return "--" + name
}

// CheckRelations checks the command's rules when the code base is loaded, so a typo stops make
// generate rather than producing code that cannot work.
func (c *Command) CheckRelations() error {
	rels, err := c.AllRelations()
	if err != nil {
		return err
	}
	for _, r := range rels {
		for _, name := range r.Others {
			if _, err := c.relationGivenExpr(name); err != nil {
				return err
			}
		}
		if r.Option != "" {
			if _, err := c.relationGivenExpr(r.Option); err != nil {
				return err
			}
		}
	}
	return nil
}

// RelationsCode for tag {{.RelationsCode}}: the generated checkRelations function.
func (c *Command) RelationsCode() string {
	rels, err := c.AllRelations()
	if err != nil {
		// CheckRelations has already refused this when the code base was loaded.
		return "// " + err.Error()
	}

	// Every option a rule mentions, sorted so the generated code does not move between runs.
	names := map[string]bool{}
	for _, r := range rels {
		if r.Option != "" {
			names[r.Option] = true
		}
		for _, n := range r.Others {
			names[n] = true
		}
	}
	sorted := make([]string, 0, len(names))
	for n := range names {
		sorted = append(sorted, n)
	}
	sort.Strings(sorted)

	var b strings.Builder
	b.WriteString("\n\n// checkRelations checks which options may be used together (generated from the relations\n")
	b.WriteString("// column of the option definitions).\n")
	b.WriteString("func (opts *" + FirstUpper(c.Route) + "Options) checkRelations() error {\n")
	b.WriteString("\tgiven := map[string]bool{\n")
	for _, n := range sorted {
		expr, _ := c.relationGivenExpr(n)
		b.WriteString(fmt.Sprintf("\t\t%q: %s,\n", n, expr))
	}
	b.WriteString("\t}\n")
	b.WriteString("\tdisplay := map[string]string{\n")
	for _, n := range sorted {
		b.WriteString(fmt.Sprintf("\t\t%q: %q,\n", n, c.relationDisplay(n)))
	}
	b.WriteString("\t}\n")
	cruds := []string{}
	for _, op := range c.Options {
		if op.IsCrud() {
			cruds = append(cruds, fmt.Sprintf("%q", op.LongName))
		}
	}
	b.WriteString("\tcruds := []string{" + strings.Join(cruds, ", ") + "}\n")
	b.WriteString("\trelations := []validate.Relation{\n")
	for _, r := range rels {
		others := make([]string, 0, len(r.Others))
		for _, o := range r.Others {
			others = append(others, fmt.Sprintf("%q", o))
		}
		b.WriteString(fmt.Sprintf("\t\t{Rule: %q, Option: %q, Group: %q, Others: []string{%s}},\n",
			r.Rule, r.Option, r.Group, strings.Join(others, ", ")))
	}
	b.WriteString("\t}\n")
	b.WriteString("\treturn validate.CheckRelations(given, display, cruds, relations)\n")
	b.WriteString("}")
	return b.String()
}
