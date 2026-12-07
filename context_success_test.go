package ki

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSuccessSupportsExplicitStatusAndExistingCalls(t *testing.T) {
	// Objetivo: conservar las llamadas existentes y permitir 202 con el mismo sobre de éxito.
	// Flujo: mensaje + cuerpo → 200; mensaje + código + cuerpo → código explícito.
	tests := []struct {
		name   string
		args   []any
		status int
		body   any
	}{
		{"default_no_body", nil, http.StatusOK, nil},
		{"default_body", []any{"payload"}, http.StatusOK, "payload"},
		{"integer_body", []any{float64(42)}, http.StatusOK, float64(42)},
		{"accepted_body", []any{http.StatusAccepted, "payload"}, http.StatusAccepted, "payload"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			writer := httptest.NewRecorder()
			ctx := &Context{Writer: writer}
			ctx.Success("ok", tc.args...)
			var response struct {
				Meta struct {
					Success bool   `json:"success"`
					Message string `json:"message"`
				} `json:"meta"`
				Body any `json:"body"`
			}
			if err := json.Unmarshal(writer.Body.Bytes(), &response); err != nil {
				t.Fatal(err)
			}
			if writer.Code != tc.status || !response.Meta.Success || response.Meta.Message != "ok" || response.Body != tc.body {
				t.Fatalf("status=%d response=%+v", writer.Code, response)
			}
		})
	}
}

func TestSuccessRejectsInvalidStatusForJSON(t *testing.T) {
	// Objetivo: evitar respuestas de éxito con códigos de error o sin soporte de cuerpo JSON.
	// Flujo: código 2xx con cuerpo → permitido; código incompatible → error explícito.
	for _, code := range []int{199, 204, 205, 400, 600} {
		writer := httptest.NewRecorder()
		ctx := &Context{Writer: writer}
		ctx.Success("bad", code, "payload")
		if writer.Code != http.StatusInternalServerError {
			t.Fatalf("code %d: got HTTP %d", code, writer.Code)
		}
	}
}
