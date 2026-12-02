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

func TestOptionalWebArgs(t *testing.T) {
	flags := flag.NewFlagSet("test", flag.ContinueOnError)
	flags.String("web", "", "")
	flags.String("C", "", "")
	flags.Bool("tui", false, "")
	for _, tc := range []struct{ input, want []string }{
		{[]string{"--tui", "--web"}, []string{"--tui", "--web="}},
		{[]string{"--web", "--tui"}, []string{"--web=", "--tui"}},
		{[]string{"--web", "-"}, []string{"--web", "-"}},
		{[]string{"--web", "named.yaml"}, []string{"--web", "named.yaml"}},
		{[]string{"-C", "--web"}, []string{"-C", "--web"}},
		{[]string{"--", "--web"}, []string{"--", "--web"}},
		{[]string{"input.yaml", "--web"}, []string{"input.yaml", "--web"}},
	} {
		if got := optionalWebArgs(tc.input, flags); !reflect.DeepEqual(got, tc.want) {
			t.Fatalf("%v: got %v, want %v", tc.input, got, tc.want)
		}
	}
}
