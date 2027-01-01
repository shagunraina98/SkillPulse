package models

import (
	"fmt"
	"strings"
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

func TestCreateLogRequestMaximumHours(t *testing.T) {
	checkBinding[CreateLogRequest](t, []bindCase{
		{"at limit", `{"hours":24,"log_date":"2026-08-16"}`, true},
		{"just over limit", `{"hours":24.1,"log_date":"2026-08-16"}`, false},
		{"over column limit", `{"hours":1000,"log_date":"2026-08-16"}`, false},
	})
}

func TestCreateLogRequestDate(t *testing.T) {
	checkBinding[CreateLogRequest](t, []bindCase{
		{"leap day", `{"hours":1,"log_date":"2028-02-29"}`, true},
		{"not a leap year", `{"hours":1,"log_date":"2026-02-29"}`, false},
		{"impossible day", `{"hours":1,"log_date":"2026-02-30"}`, false},
		{"wrong order", `{"hours":1,"log_date":"16-08-2026"}`, false},
		{"with time", `{"hours":1,"log_date":"2026-08-16T00:00:00Z"}`, false},
		{"not a date", `{"hours":1,"log_date":"nope"}`, false},
		{"missing", `{"hours":1}`, false},
	})
}

func TestCreateSkillRequestMaximumTargetHours(t *testing.T) {
	checkBinding[CreateSkillRequest](t, []bindCase{
		{"at limit", `{"name":"Go","target_hours":2147483647}`, true},
		{"over limit", `{"name":"Go","target_hours":2147483648}`, false},
	})
}

func TestCreateSkillRequestTextLengths(t *testing.T) {
	body := func(name, category string) string {
		return fmt.Sprintf(`{"name":%q,"category":%q}`, name, category)
	}
	checkBinding[CreateSkillRequest](t, []bindCase{
		{"name at limit", body(strings.Repeat("n", 100), ""), true},
		{"name over limit", body(strings.Repeat("n", 101), ""), false},
		{"limit counts characters, not bytes", body(strings.Repeat("é", 100), ""), true},
		{"category at limit", body("Go", strings.Repeat("c", 50)), true},
		{"category over limit", body("Go", strings.Repeat("c", 51)), false},
	})
}
