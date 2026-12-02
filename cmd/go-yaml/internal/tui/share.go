// Copyright 2026 The go-yaml Project Contributors
// SPDX-License-Identifier: Apache-2.0

package tui

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"errors"
	"io"
	"net/url"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"go.yaml.in/yaml/v4"
)

type shareStatusExpired struct {
	generation int
	status     string
}

type shareCopyResult struct {
	generation int
	link       string
	err        error
}

var ShareBaseURL = "https://yaml.github.io/go-yaml/"

func ShareSession(data []byte, base string) (string, error) {
	if len(data) > 8<<20 {
		return "", errors.New("session exceeds 8 MiB; export a file instead")
	}
	s, err := decodeWorkspace(data)
	if err != nil {
		return "", err
	}
	for k, o := range s.Outputs {
		o.Text = nil
		s.Outputs[k] = o
	}
	data, err = yaml.Dump(s)
	if err != nil {
		return "", err
	}
	if len(data) > 8<<20 {
		return "", errors.New("session exceeds 8 MiB; export a file instead")
	}
	var b bytes.Buffer
	zw := zlib.NewWriter(&b)
	_, _ = zw.Write(data)
	_ = zw.Close()
	if b.Len() > 1<<20 {
		return "", errors.New("compressed session exceeds 1 MiB; export a file instead")
	}
	u, err := url.Parse(base)
	if err != nil || u == nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", errors.New("invalid share base URL")
	}
	u.RawQuery = url.Values{"refresh": {strconv.FormatInt(time.Now().Unix(), 10)}}.Encode()
	u.Fragment = "session=v1." + base64.RawURLEncoding.EncodeToString(b.Bytes())
	return u.String(), nil
}

func UnshareSession(link string) ([]byte, error) {
	u, err := url.Parse(strings.TrimSpace(link))
	if err != nil || u == nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, errors.New("invalid share URL")
	}
	if !strings.HasPrefix(u.Fragment, "session=v1.") {
		return nil, errors.New("unsupported share URL version")
	}
	payload := strings.TrimPrefix(u.Fragment, "session=v1.")
	if len(payload) > base64.RawURLEncoding.EncodedLen(1<<20) {
		return nil, errors.New("share URL exceeds size limit")
	}
	compressed, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return nil, err
	}
	zr, err := zlib.NewReader(bytes.NewReader(compressed))
	if err != nil {
		return nil, err
	}
	defer zr.Close()
	data, err := io.ReadAll(io.LimitReader(zr, (8<<20)+1))
	if err != nil {
		return nil, err
	}
	if len(data) > 8<<20 {
		return nil, errors.New("session exceeds size limit")
	}
	s, err := decodeWorkspace(data)
	if err != nil {
		return nil, err
	}
	return encodeWorkspace(s)
}

func (w *workbench) sessionURL() (string, error) {
	w.settings.Input = w.base.input.Value()
	data, err := encodeWorkspace(w.settings)
	base := ShareBaseURL
	if w.host != nil && w.host.ShareBase != nil {
		base = w.host.ShareBase()
	}
	var link string
	if err == nil {
		link, err = ShareSession(data, base)
	}
	return link, err
}

func (w *workbench) share() tea.Cmd {
	link, err := w.sessionURL()
	if err != nil {
		w.status = err.Error()
		return nil
	}
	w.status = "Copying session URL..."
	w.copyGeneration++
	generation := w.copyGeneration
	copy := writeClipboard
	if w.host != nil {
		copy = w.host.Copy
	}
	return func() tea.Msg { return shareCopyResult{generation, link, copy(link)} }
}

func (w *workbench) importShare(text string) (bool, tea.Cmd) {
	text = strings.TrimSpace(text)
	if strings.ContainsAny(text, "\n\r\t ") || !strings.Contains(text, "#session=") || (!strings.HasPrefix(text, "https://") && !strings.HasPrefix(text, "http://")) {
		return false, nil
	}
	data, err := UnshareSession(text)
	if err != nil {
		w.status = err.Error()
		return true, nil
	}
	w.modal = ""
	w.menu = ""
	cmd := w.finishBrowserEdit(browserEditResult{kind: "settings", text: string(data), apply: true})
	if w.host != nil && w.host.ShareLoaded != nil {
		w.host.ShareLoaded(text)
	}
	w.status = "Shared session loaded"
	return true, cmd
}

// ShareInput wraps ordinary input in defaults or preserves a recognized session.
func ShareInput(data []byte, fresh bool) (string, error) {
	if len(data) > 8<<20 {
		return "", errors.New("input exceeds 8 MiB")
	}
	var header map[string]any
	if !fresh && yaml.Load(data, &header, yaml.WithSingleDocument()) == nil {
		_, marker := header["go-yaml"]
		_, input := header["input"]
		_, outputs := header["outputs"]
		_, args := header["args"]
		_, output := header["output"]
		version := header["version"]
		if marker || input && outputs || (version == 1 || version == 2) && (args || output) {
			return ShareSession(data, ShareBaseURL)
		}
	}
	s := defaultWorkspace()
	s.Input = string(data)
	if fresh {
		s.Input = exampleInput
	}
	encoded, err := encodeWorkspace(s)
	if err != nil {
		return "", err
	}
	return ShareSession(encoded, ShareBaseURL)
}
