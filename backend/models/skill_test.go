package models

import (
	"testing"

	"github.com/gin-gonic/gin/binding"
)

type bindCase struct {
	name  string
	body  string
	valid bool
}

// checkBinding validates each body the same way c.ShouldBindJSON does.
func checkBinding[T any](t *testing.T, cases []bindCase) {
	t.Helper()
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var req T
			err := binding.JSON.BindBody([]byte(tc.body), &req)
			if tc.valid && err != nil {
				t.Errorf("body %s: unexpected error: %v", tc.body, err)
			}
			if !tc.valid && err == nil {
				t.Errorf("body %s: expected an error, got none", tc.body)
			}
		})
	}
}

func TestCreateLogRequestMinimumHours(t *testing.T) {
	checkBinding[CreateLogRequest](t, []bindCase{
		{"normal", `{"hours":2.5,"log_date":"2026-08-16"}`, true},
		{"smallest", `{"hours":0.1,"log_date":"2026-08-16"}`, true},
		{"rounds to zero", `{"hours":0.04,"log_date":"2026-08-16"}`, false},
		{"zero", `{"hours":0,"log_date":"2026-08-16"}`, false},
		{"negative", `{"hours":-5,"log_date":"2026-08-16"}`, false},
		{"missing", `{"log_date":"2026-08-16"}`, false},
	})
}

func TestCreateSkillRequestMinimumTargetHours(t *testing.T) {
	checkBinding[CreateSkillRequest](t, []bindCase{
		{"normal", `{"name":"Go","target_hours":50}`, true},
		{"zero means no goal", `{"name":"Go","target_hours":0}`, true},
		{"omitted", `{"name":"Go"}`, true},
		{"negative", `{"name":"Go","target_hours":-1}`, false},
	})
}
