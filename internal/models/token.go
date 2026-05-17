package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Token struct {
	bun.BaseModel `bun:"table:tokens"`
	ID            string    `json:"id" bun:"id,pk"`
	Token         string    `json:"token" bun:"token,notnull"`
	UserEmail     string    `json:"email" bun:"email,notnull"`
	Type          string    `json:"type" bun:"type,notnull"`
	CreatedAt     time.Time `json:"created_at" binding:"required" bun:"created_at,notnull"`
	ExpiresAt     time.Time `json:"expires_at" binding:"required" bun:"expires_at,notnull"`
}
