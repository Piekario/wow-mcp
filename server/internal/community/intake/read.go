// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package intake

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strconv"
)

// maxDepth limits nesting of a decoded value. Real dumps have a dozen or so levels; the SavedVariables parser
// refuses more than 200 levels, so a deeper shared dump could never have been loaded by the server anyway.
const maxDepth = 100

var errTooDeep = errors.New("nested too deeply")

// decodeJSON reads exactly one JSON value and returns it with the types the SavedVariables parser produces, which
// is what every domain package expects: integers as int64, other numbers as float64, and an empty table ({} as
// well as []) as an empty []any.
func decodeJSON(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var raw any
	if err := dec.Decode(&raw); err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("data after the JSON value")
	}
	return asLuaValue(raw, 0)
}

func asLuaValue(value any, depth int) (any, error) {
	if depth > maxDepth {
		return nil, errTooDeep
	}
	switch v := value.(type) {
	case map[string]any:
		if len(v) == 0 {
			return []any{}, nil
		}
		for key, item := range v {
			converted, err := asLuaValue(item, depth+1)
			if err != nil {
				return nil, err
			}
			v[key] = converted
		}
		return v, nil
	case []any:
		for i, item := range v {
			converted, err := asLuaValue(item, depth+1)
			if err != nil {
				return nil, err
			}
			v[i] = converted
		}
		return v, nil
	case json.Number:
		return luaNumber(v.String())
	}
	return value, nil
}

// luaNumber reads a number the way savedvars does: an integer when it fits int64, otherwise a float.
func luaNumber(text string) (any, error) {
	if n, err := strconv.ParseInt(text, 10, 64); err == nil {
		return n, nil
	}
	f, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return nil, err
	}
	return f, nil
}
