package client

import (
	"fmt"
	"net/http"
	"reflect"
	"sort"
	"strings"
)

// NPMplus versions differ in which fields their endpoints accept and reject unknown
// properties with HTTP 400. The server publishes its OpenAPI document at /api/schema, so the
// client reads it once and trims request bodies to what the connected version understands.

type apiSchema struct {
	Paths map[string]map[string]struct {
		RequestBody struct {
			Content map[string]struct {
				Schema schemaObj `json:"schema"`
			} `json:"content"`
		} `json:"requestBody"`
	} `json:"paths"`
}

type schemaObj struct {
	Properties map[string]schemaProp `json:"properties"`
}

type schemaProp struct {
	Items *schemaObj `json:"items"`
}

func (c *Client) loadSchema() *apiSchema {
	c.schemaOnce.Do(func() {
		var s apiSchema
		if err := c.raw(http.MethodGet, "/api/schema", nil, &s); err == nil && len(s.Paths) > 0 {
			c.schema = &s
		}
	})
	return c.schema
}

// allowedProps returns the accepted request properties for the operation, or nil if unknown.
func (s *apiSchema) allowedProps(k Kind, method string, item bool) *schemaObj {
	prefix := strings.TrimPrefix(string(k), "/api")
	for p, ops := range s.Paths {
		if p != prefix && !(strings.HasPrefix(p, prefix+"/{") && strings.Count(p, "/") == strings.Count(prefix, "/")+1) {
			continue
		}
		if item != (p != prefix) {
			continue
		}
		op, ok := ops[strings.ToLower(method)]
		if !ok {
			continue
		}
		if ct, ok := op.RequestBody.Content["application/json"]; ok && len(ct.Schema.Properties) > 0 {
			o := ct.Schema
			return &o
		}
	}
	return nil
}

func isZero(v any) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.Slice, reflect.Map:
		return rv.Len() == 0
	}
	return rv.IsZero()
}

// trim drops default-valued properties the server does not know and fails on non-default ones.
func trim(payload map[string]any, allowed map[string]schemaProp, where string) error {
	var bad []string
	for key, val := range payload {
		prop, ok := allowed[key]
		if !ok {
			if isZero(val) {
				delete(payload, key)
			} else {
				bad = append(bad, key)
			}
			continue
		}
		if key == "locations" && prop.Items != nil {
			if locs, ok := val.([]map[string]any); ok {
				for i, l := range locs {
					if err := trim(l, prop.Items.Properties, fmt.Sprintf("%s.locations[%d]", where, i)); err != nil {
						return err
					}
				}
			}
		}
	}
	if len(bad) > 0 {
		sort.Strings(bad)
		return fmt.Errorf("%s: this NPMplus version does not support setting %s", where, strings.Join(bad, ", "))
	}
	return nil
}

// Filter adapts a request body to the connected NPMplus version.
func (c *Client) filter(k Kind, method string, item bool, payload map[string]any) error {
	s := c.loadSchema()
	if s == nil {
		return nil
	}
	allowed := s.allowedProps(k, method, item)
	if allowed == nil {
		return nil
	}
	return trim(payload, allowed.Properties, strings.TrimPrefix(string(k), "/api/nginx/"))
}
