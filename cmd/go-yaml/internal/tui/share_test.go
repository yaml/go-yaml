// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func TestShareRoundTrip(t *testing.T) {
	s := defaultWorkspace()
	s.Input = "hello: 世界\n"
	o := s.Outputs[1]
	text := "cached"
	o.Text = &text
	s.Outputs[1] = o
	data, _ := encodeWorkspace(s)
	link, err := ShareSession(data, "https://example.com/demo/")
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(link)
	if err != nil {
		t.Fatal(err)
	}
	epoch, err := strconv.ParseInt(parsed.Query().Get("refresh"), 10, 64)
	if err != nil || time.Since(time.Unix(epoch, 0)) > 10*time.Second {
		t.Fatal("missing current refresh timestamp")
	}
	restored, err := UnshareSession(link)
	if err != nil {
		t.Fatal(err)
	}
	got, err := decodeWorkspace(restored)
	if err != nil || got.Input != s.Input || got.Outputs[1].Text != nil {
		t.Fatalf("bad roundtrip: %v", err)
	}
	w := testWorkbench(t)
	before := w.base.input.Value()
	ok, _ := w.importShare("https://example.com/#session=v9.bad")
	if !ok || w.base.input.Value() != before {
		t.Fatal("invalid link changed input")
	}
	for _, plain := range []string{"https://example.com/", "url: " + link, "\"" + link + "\""} {
		if ok, _ := w.importShare(plain); ok {
			t.Fatal("recognized ordinary input")
		}
	}
	if _, err = UnshareSession("https://example.com/#session=v1." + strings.Repeat("A", 2<<20)); err == nil {
		t.Fatal("accepted oversize URL")
	}
}

func TestSharePasteAndLimits(t *testing.T) {
	s := defaultWorkspace()
	s.Input = "loaded: true\n"
	data, _ := encodeWorkspace(s)
	link, err := ShareSession(data, ShareBaseURL)
	if err != nil {
		t.Fatal(err)
	}
	w := testWorkbench(t)
	_, _ = w.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(" \n" + link + "\n"), Paste: true})
	if w.base.input.Value() != s.Input {
		t.Fatal("bracketed paste did not load session")
	}
	if _, err := ShareSession([]byte(strings.Repeat("x", (8<<20)+1)), ShareBaseURL); err == nil {
		t.Fatal("oversize input accepted")
	}
	var b bytes.Buffer
	z := zlib.NewWriter(&b)
	_, _ = z.Write([]byte(strings.Repeat("x", (8<<20)+1)))
	_ = z.Close()
	bomb := ShareBaseURL + "#session=v1." + base64.RawURLEncoding.EncodeToString(b.Bytes())
	if _, err := UnshareSession(bomb); err == nil {
		t.Fatal("oversize expanded session accepted")
	}
	for _, bad := range []string{"v1.bad!", "v1.eA", "v2.bad"} {
		if _, err := UnshareSession(ShareBaseURL + "#session=" + bad); err == nil {
			t.Fatal("invalid payload accepted")
		}
	}
}

func TestShareStatusExpiry(t *testing.T) {
	w := testWorkbench(t)
	w.copyGeneration = 2
	_, cmd := w.Update(shareCopyResult{generation: 2, link: "https://example.com/"})
	if cmd == nil || w.status != "Session URL copied..." {
		t.Fatal("missing confirmation or expiry timer")
	}
	expired := shareStatusExpired{2, w.status}
	w.Update(expired)
	if w.status != "Ready" {
		t.Fatal("confirmation did not expire")
	}
	w.status = "Newer status"
	w.Update(expired)
	if w.status != "Newer status" {
		t.Fatal("expiry replaced newer status")
	}
	w.status = expired.status
	w.copyGeneration++
	w.Update(expired)
	if w.status != expired.status {
		t.Fatal("old expiry cleared a newer copy")
	}
}

func TestShareInputFiles(t *testing.T) {
	for _, input := range []string{"", "a: b\n", "broken: [", "one\n---\ntwo\n"} {
		link, err := ShareInput([]byte(input), false)
		if err != nil {
			t.Fatal(err)
		}
		data, err := UnshareSession(link)
		if err != nil {
			t.Fatal(err)
		}
		s, err := decodeWorkspace(data)
		if err != nil || s.Input != input || s.Count != 2 {
			t.Fatalf("input lost: %+v %v", s, err)
		}
	}
	link, err := ShareInput(nil, true)
	if err != nil {
		t.Fatal(err)
	}
	data, err := UnshareSession(link)
	if err != nil {
		t.Fatal(err)
	}
	s, err := decodeWorkspace(data)
	if err != nil || s.Input != exampleInput {
		t.Fatal("missing example", err)
	}
	if _, err := ShareInput([]byte("go-yaml: test\noutputs: invalid\n"), false); err == nil {
		t.Fatal("invalid session treated as ordinary input")
	}
}
