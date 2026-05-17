package models

import (
	"time"

	"github.com/uptrace/bun"
)

type Role string

const (
	UserRole  Role = "user"
	AdminRole Role = "admin"
)

type User struct {
	bun.BaseModel `bun:"table:users"`
	ID            string    `json:"id" bun:"id,pk"`
	Username      string    `json:"username" bun:"username,notnull"`
	Email         string    `json:"email" bun:"email,unique,notnull"`
	Password      string    `json:"-" bun:"password,notnull"`
	Role          Role      `json:"role" bun:"role,notnull"`
	Verified      bool      `json:"is_verified" bun:"is_verified"`
	CreatedAt     time.Time `json:"created_at" bun:"created_at,notnull"`
	UpdatedAt     time.Time `json:"updated_at" bun:"updated_at,notnull"`
}
