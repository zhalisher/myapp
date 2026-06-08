package model

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	ID           uuid.UUID
	Email        string
	PasswordHash string
	Name         string
	IsVerified   bool
	Role         Role

	CreatedAt time.Time
	UpdatedAt time.Time

	// random gen token after user call ForgotPasswor
	PasswordResetToken string
	// expire time of this token
	PasswordResetExpiry time.Time
	VerificationToken   string
	VerificationExpiry  time.Time
}

type Role string

const (
	RoleUser  Role = "user"
	RoleAdmin Role = "admin"
)
