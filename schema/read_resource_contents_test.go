package schema_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/viant/mcp-protocol/schema"
)

func TestReadResourceResultSerializesOneContentAlternative(t *testing.T) {
	mime := "text/html;profile=mcp-app"
	uri := "ui://example/viewer.html"
	result := schema.ReadResourceResult{
		ResultType: schema.ResultTypeComplete,
		CacheScope: schema.ReadResourceResultCacheScopePrivate,
		Contents: []schema.ReadResourceResultContentsElem{
			{Uri: uri, MimeType: &mime, Text: "<h1>Viewer</h1>", Meta: map[string]any{"ui": map[string]any{"csp": map[string]any{}}}},
			{Uri: "file:///fixture/image", Blob: "YQ=="},
		},
	}
	wire, err := json.Marshal(result)
	require.NoError(t, err)
	require.JSONEq(t, `{
		"resultType":"complete","cacheScope":"private","ttlMs":0,
		"contents":[
			{"uri":"ui://example/viewer.html","mimeType":"text/html;profile=mcp-app","text":"<h1>Viewer</h1>","_meta":{"ui":{"csp":{}}}},
			{"uri":"file:///fixture/image","blob":"YQ=="}
		]
	}`, string(wire))
}

func TestReadResourceContentsPreserveEmptyAndLegacyAlternatives(t *testing.T) {
	tests := []struct {
		name string
		wire string
		want string
	}{
		{"empty text", `{"uri":"file:///empty","text":""}`, `{"uri":"file:///empty","text":""}`},
		{"empty blob", `{"uri":"file:///empty","blob":""}`, `{"uri":"file:///empty","blob":""}`},
		{"legacy text", `{"uri":"file:///example","text":"hello","blob":""}`, `{"uri":"file:///example","text":"hello"}`},
		{"legacy blob", `{"uri":"file:///example","text":"","blob":"YQ=="}`, `{"uri":"file:///example","blob":"YQ=="}`},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var item schema.ReadResourceResultContentsElem
			require.NoError(t, json.Unmarshal([]byte(test.wire), &item))
			wire, err := json.Marshal(item)
			require.NoError(t, err)
			require.JSONEq(t, test.want, string(wire))
		})
	}
}
