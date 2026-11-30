package main

import (
	"flag"
	"reflect"
	"testing"
)

func TestOrderedOutputFlags(t *testing.T) {
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	for name := range tuiOutputFormats {
		flags.Bool(name, false, "")
	}
	flags.String("C", "", "")
	var formats []string
	trackOutputFlags(flags, &formats)
	err := flags.Parse([]string{"-Y", "-e", "-j", "-Y", "--JSON", "-n=false", "-C", "-t", "--", "-N"})
	want := []string{"yaml-preserved", "events", "json", "yaml-preserved", "json-pretty"}
	if err != nil || !reflect.DeepEqual(formats, want) {
		t.Fatalf("formats: %v, error: %v", formats, err)
	}
	if flags.Lookup("Y").Value.String() != "true" || flags.Lookup("n").Value.String() != "false" {
		t.Fatal("tracking changed boolean flag behavior")
	}
}

func TestOptionalSessionArgs(t *testing.T) {
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.String("session", "", "")
	flags.String("C", "", "")
	flags.Bool("tui", false, "")
	for _, tc := range []struct{ input, want []string }{
		{[]string{"--tui", "--session"}, []string{"--tui", "--session="}},
		{[]string{"--session", "--tui"}, []string{"--session=", "--tui"}},
		{[]string{"--session", "named.yaml"}, []string{"--session", "named.yaml"}},
		{[]string{"-C", "--session"}, []string{"-C", "--session"}},
		{[]string{"--", "--session"}, []string{"--", "--session"}},
		{[]string{"input.yaml", "--session"}, []string{"input.yaml", "--session"}},
	} {
		if got := optionalSessionArgs(tc.input, flags); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%v: got %v, want %v", tc.input, got, tc.want)
		}
	}
}
