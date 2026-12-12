package dto

import "time"

type UserResponse struct {
	ID            string     `json:"id"`
	RoleID        int        `json:"role_id"`
	RoleName      string     `json:"role_name"`
	Username      string     `json:"username"`
	Email         string     `json:"email"`
	FirstName     string     `json:"first_name"`
	LastName      string     `json:"last_name"`
	Phone         string     `json:"phone"`
	Department    string     `json:"department"`
	Status        string     `json:"status"`
	IsActive      bool       `json:"is_active"`
	EmailVerified bool       `json:"email_verified"`
	VerifiedAt    *time.Time `json:"verified_at"`
	CreatedAt     time.Time  `json:"created_at"`
}

type CreateUserRequest struct {
	RoleID     int    `json:"role_id" binding:"required,gt=0"`
	Username   string `json:"username" binding:"omitempty,min=3,max=100"`
	Email      string `json:"email" binding:"required,email"`
	Password   string `json:"password" binding:"required,min=8"`
	FirstName  string `json:"first_name" binding:"required,max=100"`
	LastName   string `json:"last_name" binding:"required,max=100"`
	Phone      string `json:"phone" binding:"omitempty,max=32"`
	Department string `json:"department" binding:"omitempty,max=100"`
}

type VerifyStaffOTPRequest struct {
	VerificationID string `json:"verification_id" binding:"required"`
	Email          string `json:"email" binding:"required,email"`
	OTP            string `json:"otp" binding:"required,len=6"`
}

type ResendStaffOTPRequest struct {
	VerificationID string `json:"verification_id"`
	Email          string `json:"email" binding:"required,email"`
}

type UpdateUserStatusRequest struct {
	IsActive bool   `json:"is_active"`
	Status   string `json:"status" binding:"omitempty,oneof=ACTIVE SUSPENDED DISABLED"`
}

// ChangeOwnPasswordRequest lets a signed-in staff member replace their own password.
type ChangeOwnPasswordRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required,min=8,max=72"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}
