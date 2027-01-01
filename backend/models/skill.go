package models

import "time"

type Skill struct {
	ID          int       `json:"id"`
	Name        string    `json:"name"`
	Category    string    `json:"category"`
	TargetHours int       `json:"target_hours"`
	TotalHours  float64   `json:"total_hours"`
	CreatedAt   time.Time `json:"created_at"`
}

type CreateSkillRequest struct {
	Name        string `json:"name" binding:"required,max=100"`
	Category    string `json:"category" binding:"max=50"`
	TargetHours int    `json:"target_hours" binding:"gte=0,lte=2147483647"` // max of the INT column
}

type LearningLog struct {
	ID        int       `json:"id"`
	SkillID   int       `json:"skill_id"`
	Hours     float64   `json:"hours"`
	Notes     string    `json:"notes"`
	LogDate   string    `json:"log_date"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateLogRequest struct {
	Hours   float64 `json:"hours" binding:"required,gte=0.1,lte=24"` // a log covers one day
	Notes   string  `json:"notes"`
	LogDate string  `json:"log_date" binding:"required,datetime=2006-01-02"`
}

type Dashboard struct {
	TotalSkills int     `json:"total_skills"`
	TotalHours  float64 `json:"total_hours"`
	TotalLogs   int     `json:"total_logs"`
	TopSkill    string  `json:"top_skill"`
}
