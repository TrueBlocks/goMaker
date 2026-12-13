package types

import (
	"strings"
	"testing"
)

func relationsTestCommand() Command {
	c := Command{
		Route:     "monitors",
		Relations: "one-of:job+decache",
		Options: []Option{
			{LongName: "addrs", OptionType: "positional", DataType: "list<addr>", Relations: "excludes:list+count"},
			{LongName: "delete", OptionType: "switch", DataType: "<boolean>", Attributes: "visible|docs|crud", Relations: "one-of:job"},
			{LongName: "undelete", OptionType: "switch", DataType: "<boolean>", Attributes: "visible|docs|crud", Relations: "one-of:job|excludes:delete+remove"},
			{LongName: "remove", OptionType: "switch", DataType: "<boolean>", Attributes: "visible|docs|crud", Relations: "one-of:job"},
			{LongName: "clean", OptionType: "switch", DataType: "<boolean>", Relations: "one-of:job"},
			{LongName: "list", OptionType: "switch", DataType: "<boolean>", Relations: "one-of:job"},
			{LongName: "count", OptionType: "switch", DataType: "<boolean>", Relations: "one-of:job"},
			{LongName: "truncate", OptionType: "flag", DataType: "<blknum>", DefVal: "NOPOS"},
			{LongName: "staged", OptionType: "switch", DataType: "<boolean>"},
		},
	}
	for i := range c.Options {
		c.Options[i].DefVal = strings.ReplaceAll(c.Options[i].DefVal, "NOPOS", "base.NOPOS")
		c.Options[i].GoName = c.Options[i].toGoName()
		c.Options[i].GoOptionsType = c.Options[i].toGoOptionsType()
	}
	return c
}

func TestParseRelations(t *testing.T) {
	rels, err := parseRelations("undelete", "one-of:job|excludes:delete+remove")
	if err != nil {
		t.Fatal(err)
	}
	if len(rels) != 2 || rels[0].Rule != "one-of" || rels[0].Group != "job" ||
		rels[1].Rule != "excludes" || strings.Join(rels[1].Others, ",") != "delete,remove" {
		t.Errorf("unexpected relations: %+v", rels)
	}

	rels, err = parseRelations("dry_run", "requires-any:tag+pin")
	if err != nil || len(rels) != 1 || rels[0].Rule != "requires-any" || strings.Join(rels[0].Others, ",") != "tag,pin" {
		t.Errorf("requires-any: unexpected relations %+v (%v)", rels, err)
	}

	bad := map[string]string{
		"no colon":             "excludes",
		"unknown rule":         "excluded:list",
		"unbuilt rule":         "together:list+count",
		"empty name":           "excludes:list+",
		"group from an option": "one-of:job+decache",
	}
	for name, field := range bad {
		if _, err := parseRelations("clean", field); err == nil {
			t.Errorf("%s: %q was accepted", name, field)
		}
	}
	if _, err := parseRelations("", "excludes:list"); err == nil {
		t.Error("excludes on the command row was accepted")
	}
}

func TestCheckRelationsNames(t *testing.T) {
	c := relationsTestCommand()
	if err := c.CheckRelations(); err != nil {
		t.Fatal(err)
	}
	c.Options[4].Relations = "excludes:lsit"
	if err := c.CheckRelations(); err == nil || !strings.Contains(err.Error(), "lsit") {
		t.Errorf("a misspelled option was not refused: %v", err)
	}
}

func TestRelationGivenExpr(t *testing.T) {
	c := relationsTestCommand()
	want := map[string]string{
		"addrs":    "len(opts.Addrs) > 0",
		"clean":    "opts.Clean",
		"decache":  "opts.Globals.Decache",
		"truncate": "opts.Truncate != base.NOPOS",
	}
	for name, expr := range want {
		got, err := c.relationGivenExpr(name)
		if err != nil {
			t.Fatal(err)
		}
		if got != expr {
			t.Errorf("%s: got %q, want %q", name, got, expr)
		}
	}
}

func TestRelationsCode(t *testing.T) {
	c := relationsTestCommand()
	if !c.HasRelations() {
		t.Fatal("expected relations")
	}
	code := c.RelationsCode()
	for _, want := range []string{
		"func (opts *MonitorsOptions) checkRelations() error {",
		`"decache": opts.Globals.Decache,`,
		`"addrs": "addrs",`,
		`"clean": "--clean",`,
		`cruds := []string{"delete", "undelete", "remove"}`,
		`{Rule: "one-of", Option: "", Group: "job", Others: []string{"decache"}},`,
		`{Rule: "excludes", Option: "undelete", Group: "", Others: []string{"delete", "remove"}},`,
		"return validate.CheckRelations(given, display, cruds, relations)",
	} {
		if !strings.Contains(code, want) {
			t.Errorf("generated code is missing %q\n%s", want, code)
		}
	}
	if strings.Contains(code, "staged") {
		t.Error("an option no rule names was included")
	}
}
