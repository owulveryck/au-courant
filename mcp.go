package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/owulveryck/au-courant/core"
)

const server = "au-courant"

// serveMCP offers the forms as MCP tools over stdio. It validates and writes
// nothing: publishing is left to the PostToolUse hook, which knows for certain
// which session is speaking. Its answer must not pass for a publication. Every so often, it looks for a change in the list
// of subjects and tells the client.
func serveMCP(ctx context.Context, src core.Source, every time.Duration, in io.Reader, out io.Writer) error {
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	var mu sync.Mutex
	enc := json.NewEncoder(out)
	send := func(v any) error {
		mu.Lock()
		defer mu.Unlock()
		return enc.Encode(v)
	}
	go func() {
		last, _ := src.Subjects(ctx)
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(every):
			}
			now, err := src.Subjects(ctx)
			if err == nil && !slices.Equal(core.Names(now), core.Names(last)) {
				last = now
				send(map[string]any{"jsonrpc": "2.0", "method": "notifications/tools/list_changed"})
			}
		}
	}()
	r := bufio.NewReader(in)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 1 {
			if resp := answer(ctx, src, line); resp != nil {
				if err := send(resp); err != nil {
					return err
				}
			}
		}
		if errors.Is(err, io.EOF) {
			return nil
		}
		if err != nil {
			return err
		}
	}
}

const validOnly = "Formulaire valide, pas encore publié. Un message d'au-courant confirme la publication. " +
	"Sans ce message, considère que les autres sessions n'en savent rien et dis-le à la personne."

func answer(ctx context.Context, src core.Source, line []byte) map[string]any {
	var req struct {
		ID     json.RawMessage `json:"id"`
		Method string          `json:"method"`
		Params struct {
			ProtocolVersion string         `json:"protocolVersion"`
			Name            string         `json:"name"`
			Arguments       map[string]any `json:"arguments"`
		} `json:"params"`
	}
	fail := func(id any, code int, msg string) map[string]any {
		return map[string]any{"jsonrpc": "2.0", "id": id, "error": map[string]any{"code": code, "message": msg}}
	}
	if err := json.Unmarshal(line, &req); err != nil {
		return fail(nil, -32700, err.Error())
	}
	if req.ID == nil {
		return nil // a notification
	}
	ok := func(result any) map[string]any {
		return map[string]any{"jsonrpc": "2.0", "id": req.ID, "result": result}
	}
	switch req.Method {
	case "initialize":
		return ok(map[string]any{
			"protocolVersion": req.Params.ProtocolVersion,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": true}},
			"serverInfo":      map[string]any{"name": server, "version": "0"},
		})
	case "ping":
		return ok(map[string]any{})
	case "tools/list":
		subjects, err := src.Subjects(ctx)
		if err != nil {
			return fail(req.ID, -32603, err.Error())
		}
		tools := []any{}
		if len(subjects) > 0 {
			for _, name := range []string{core.ToolIntent, core.ToolDecision} {
				tools = append(tools, map[string]any{
					"name": name, "description": core.Forms[name].About, "inputSchema": core.Forms[name].Schema(subjects),
				})
			}
		}
		return ok(map[string]any{"tools": tools})
	case "tools/call":
		f, known := core.Forms[req.Params.Name]
		if !known {
			return fail(req.ID, -32602, "outil inconnu "+req.Params.Name)
		}
		subjects, err := src.Subjects(ctx)
		if err != nil {
			return fail(req.ID, -32603, err.Error())
		}
		text, bad := validOnly, false
		if _, _, _, err := f.Parse(req.Params.Arguments, subjects); err != nil {
			text, bad = "Déclaration refusée : "+err.Error(), true
		}
		return ok(map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}, "isError": bad})
	}
	return fail(req.ID, -32601, "méthode inconnue "+req.Method)
}
