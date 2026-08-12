package template

import (
	"testing"
)

func TestRender(t *testing.T) {
	ctx := map[string]any{
		"my": map[string]any{
			"httpResponse": map[string]any{
				"status": 200,
				"data": map[string]any{
					"id":   15,
					"name": "Alice",
				},
			},
		},
		"users": map[string]any{
			"httpResponse": map[string]any{
				"status": 200,
				"data": map[string]any{
					"users": []any{
						map[string]any{"first_name": "Gelson", "id": 101},
						map[string]any{"first_name": "Maria", "id": 102},
					},
				},
			},
		},
	}

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "User syntax without leading dot",
			input:    "https://dummyjson.com/users/{{my.httpResponse.data.id}}",
			expected: "https://dummyjson.com/users/15",
		},
		{
			name:     "User syntax with spaces inside brackets",
			input:    "https://dummyjson.com/users/{{ my.httpResponse.data.id }}",
			expected: "https://dummyjson.com/users/15",
		},
		{
			name:     "Standard Go syntax with leading dot",
			input:    "https://dummyjson.com/users/{{.my.httpResponse.data.id}}",
			expected: "https://dummyjson.com/users/15",
		},
		{
			name:     "JSONPath array index notation with $ prefix",
			input:    "User name: {{ $.users.httpResponse.data.users[0].first_name }}",
			expected: "User name: Gelson",
		},
		{
			name:     "JSONPath array index notation second element ID",
			input:    "ID: {{ users.httpResponse.data.users[1].id }}",
			expected: "ID: 102",
		},
		{
			name:     "Multiple interpolations",
			input:    "Hello {{my.httpResponse.data.name}} with ID {{my.httpResponse.data.id}}",
			expected: "Hello Alice with ID 15",
		},
		{
			name:     "Missing variable or nil path returns empty string without error",
			input:    "https://jsonplaceholder.typicode.com/todos/{{ httpRequestss.httpResponse.data.id }}",
			expected: "https://jsonplaceholder.typicode.com/todos/",
		},
		{
			name:     "Nested sprintf with base64UrlEncode and spaces in format string",
			input:    `{{base64UrlEncode (sprintf "To: %s\r\nSubject: %s\r\n\r\n%s" "dest@ex.com" "Hello" "World")}}`,
			expected: "VG86IGRlc3RAZXguY29tDQpTdWJqZWN0OiBIZWxsbw0KDQpXb3JsZA==",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := Render(tt.input, ctx)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result != tt.expected {
				t.Errorf("got %q, want %q", result, tt.expected)
			}
		})
	}
}
