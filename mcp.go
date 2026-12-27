package main

import (
	"bufio"
	"encoding/json"
	"errors"
	"io"
)

// serveMCP offers the forms as MCP tools over stdio. It validates and writes
// nothing: publishing is left to the PostToolUse hook, which knows for certain
// which session is speaking.
func serveMCP(zones []Zone, in io.Reader, out io.Writer) error {
	enc := json.NewEncoder(out)
	r := bufio.NewReader(in)
	for {
		line, err := r.ReadBytes('\n')
		if len(line) > 1 {
			if resp := answer(zones, line); resp != nil {
				if err := enc.Encode(resp); err != nil {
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

func answer(zones []Zone, line []byte) map[string]any {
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
			"capabilities":    map[string]any{"tools": map[string]any{}},
			"serverInfo":      map[string]any{"name": server, "version": "0"},
		})
	case "ping":
		return ok(map[string]any{})
	case "tools/list":
		tools := []any{}
		if len(zones) > 0 {
			for _, name := range []string{toolIntent, toolDecision} {
				tools = append(tools, map[string]any{
					"name": name, "description": forms[name].about, "inputSchema": forms[name].schema(zones),
				})
			}
		}
		return ok(map[string]any{"tools": tools})
	case "tools/call":
		f, known := forms[req.Params.Name]
		if !known {
			return fail(req.ID, -32602, "outil inconnu "+req.Params.Name)
		}
		text, bad := "Déclaration valide.", false
		if _, _, err := f.parse(req.Params.Arguments, zones); err != nil {
			text, bad = "Déclaration refusée : "+err.Error(), true
		}
		return ok(map[string]any{"content": []any{map[string]any{"type": "text", "text": text}}, "isError": bad})
	}
	return fail(req.ID, -32601, "méthode inconnue "+req.Method)
}
