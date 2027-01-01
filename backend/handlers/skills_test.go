package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

// Invalid bodies are rejected before the database is used, so no MySQL is needed.
func TestCreateSkillRejectsInvalidBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/api/skills", CreateSkill)

	cases := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{`},
		{"missing name", `{}`},
		{"negative target hours", `{"name":"Go","target_hours":-1}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/skills", strings.NewReader(tc.body))
			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
			}
			var res map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
				t.Fatalf("response is not JSON: %v", err)
			}
			if res["error"] == "" {
				t.Error("response has no error message")
			}
		})
	}
}
