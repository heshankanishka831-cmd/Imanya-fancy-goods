package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"distribution-management/internal/audit/service"
	otpSvc "distribution-management/internal/otp/service"
	"distribution-management/internal/platform/email"
	"distribution-management/internal/users/dto"
	"distribution-management/internal/users/model"
	"distribution-management/internal/users/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

const (
	SuperAdminRoleID          = 1
	DesignatedSuperAdminID    = "00000000-0000-0000-0000-000000000001"
	DesignatedSuperAdminEmail = "imanyafancygoods@gmail.com"
)

type UserService interface {
	SetOTPService(otpService otpSvc.OTPService, db *gorm.DB)
	CreateUser(ctx context.Context, actorID string, req *dto.CreateUserRequest, ip, ua string) (*dto.UserResponse, error)
	CreateStaffWithOTP(ctx context.Context, actorID string, req *dto.CreateUserRequest, ip, ua string) (*dto.UserResponse, *otpSvc.OTPChallenge, error)
	VerifyStaffOTP(ctx context.Context, actorID string, req *dto.VerifyStaffOTPRequest, ip, ua string) (*dto.UserResponse, error)
	ResendStaffOTP(ctx context.Context, actorID string, req *dto.ResendStaffOTPRequest, ip, ua string) (*otpSvc.OTPChallenge, error)
	ListUsers(ctx context.Context, page, limit int) ([]dto.UserResponse, int64, error)
	GetUserByID(ctx context.Context, id string) (*dto.UserResponse, error)
	UpdateUserStatus(ctx context.Context, actorID, targetID string, isActive bool, ip, ua string) error
	UpdateUserRole(ctx context.Context, actorID, targetID string, newRoleID int, ip, ua string) error
	GetRoles(ctx context.Context) ([]model.Role, error)
	ChangeOwnPassword(ctx context.Context, userID string, req *dto.ChangeOwnPasswordRequest, ip, ua string) error
}

type userService struct {
	repo         repository.UserRepository
	auditService service.AuditService
	otpService   otpSvc.OTPService
	db           *gorm.DB
}

func NewUserService(repo repository.UserRepository, auditService service.AuditService) UserService {
	return &userService{repo: repo, auditService: auditService}
}

func (s *userService) SetOTPService(otpService otpSvc.OTPService, db *gorm.DB) {
	s.otpService = otpService
	s.db = db
}

func (s *userService) CreateUser(ctx context.Context, actorID string, req *dto.CreateUserRequest, ip, ua string) (*dto.UserResponse, error) {
	user, _, err := s.CreateStaffWithOTP(ctx, actorID, req, ip, ua)
	return user, err
}

func (s *userService) CreateStaffWithOTP(ctx context.Context, actorID string, req *dto.CreateUserRequest, ip, ua string) (*dto.UserResponse, *otpSvc.OTPChallenge, error) {
	if req.RoleID == SuperAdminRoleID {
		return nil, nil, errors.New("cannot assign Super Administrator role: only one designated Super Admin is allowed")
	}

	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.TrimSpace(req.Username)
	if username == "" {
		username = cleanEmail
	}

	// Check existing email
	if existing, _ := s.repo.GetByEmail(ctx, cleanEmail); existing != nil {
		return nil, nil, errors.New("a user with this email address already exists")
	}

	// Check existing username
	if existing, _ := s.repo.GetByUsername(ctx, username); existing != nil {
		return nil, nil, errors.New("this username is already taken")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), 10)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to hash password: %w", err)
	}

	requireOTP := s.otpService != nil
	status := model.StatusActive
	if requireOTP {
		status = model.StatusPendingVerification
	}

	user := &model.User{
		RoleID:        req.RoleID,
		Username:      username,
		Email:         cleanEmail,
		PasswordHash:  string(hashedPassword),
		FirstName:     strings.TrimSpace(req.FirstName),
		LastName:      strings.TrimSpace(req.LastName),
		Phone:         strings.TrimSpace(req.Phone),
		Department:    strings.TrimSpace(req.Department),
		Status:        status,
		IsActive:      !requireOTP,
		EmailVerified: !requireOTP,
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, nil, err
	}

	var challenge *otpSvc.OTPChallenge
	if requireOTP {
		challenge, err = s.otpService.IssueOTP(ctx, otpSvc.IssueOTPParams{
			Purpose:       email.PurposeStaffVerify,
			Email:         user.Email,
			RecipientName: strings.TrimSpace(user.FirstName + " " + user.LastName),
			UserID:        &user.ID,
			RequestIP:     ip,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("staff account created but failed to send verification email: %w", err)
		}
	}

	// Reload with Role
	freshUser, _ := s.repo.GetByID(ctx, user.ID)

	s.auditService.LogAction(ctx, &actorID, "CREATE_USER", "users", user.ID, nil, freshUser, ip, ua)

	return toUserResponse(freshUser), challenge, nil
}

func (s *userService) VerifyStaffOTP(ctx context.Context, actorID string, req *dto.VerifyStaffOTPRequest, ip, ua string) (*dto.UserResponse, error) {
	if s.otpService == nil || s.db == nil {
		return nil, errors.New("OTP verification service is not configured")
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))
	var updatedUser *model.User

	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if _, err := s.otpService.VerifyAndConsume(ctx, tx, req.VerificationID, cleanEmail, email.PurposeStaffVerify, req.OTP); err != nil {
			return err
		}
		now := time.Now().UTC()
		res := tx.Model(&model.User{}).
			Where("LOWER(email) = ?", cleanEmail).
			Updates(map[string]interface{}{
				"email_verified": true,
				"is_active":      true,
				"status":         model.StatusActive,
				"verified_at":    now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errors.New("staff user not found")
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	updatedUser, err = s.repo.GetByEmail(ctx, cleanEmail)
	if err != nil {
		return nil, err
	}
	s.auditService.LogAction(ctx, &actorID, "VERIFY_STAFF_EMAIL", "users", updatedUser.ID, nil, map[string]string{"status": model.StatusActive}, ip, ua)
	return toUserResponse(updatedUser), nil
}

func (s *userService) ResendStaffOTP(ctx context.Context, actorID string, req *dto.ResendStaffOTPRequest, ip, ua string) (*otpSvc.OTPChallenge, error) {
	if s.otpService == nil {
		return nil, errors.New("OTP verification service is not configured")
	}
	cleanEmail := strings.ToLower(strings.TrimSpace(req.Email))
	user, err := s.repo.GetByEmail(ctx, cleanEmail)
	if err != nil || user == nil {
		return nil, errors.New("staff user not found")
	}
	if user.EmailVerified && user.Status == model.StatusActive {
		return nil, errors.New("staff account is already verified")
	}

	recipientName := strings.TrimSpace(user.FirstName + " " + user.LastName)
	var challenge *otpSvc.OTPChallenge
	if strings.TrimSpace(req.VerificationID) != "" {
		challenge, err = s.otpService.ResendOTP(ctx, req.VerificationID, email.PurposeStaffVerify, recipientName)
	} else {
		challenge, err = s.otpService.IssueOTP(ctx, otpSvc.IssueOTPParams{
			Purpose:       email.PurposeStaffVerify,
			Email:         user.Email,
			RecipientName: recipientName,
			UserID:        &user.ID,
			RequestIP:     ip,
		})
	}
	if err != nil {
		return nil, err
	}
	s.auditService.LogAction(ctx, &actorID, "RESEND_STAFF_OTP", "users", user.ID, nil, nil, ip, ua)
	return challenge, nil
}

func (s *userService) ListUsers(ctx context.Context, page, limit int) ([]dto.UserResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}
	offset := (page - 1) * limit

	users, total, err := s.repo.List(ctx, limit, offset)
	if err != nil {
		return nil, 0, err
	}

	var res []dto.UserResponse
	for _, u := range users {
		res = append(res, *toUserResponse(&u))
	}

	return res, total, nil
}

func (s *userService) GetUserByID(ctx context.Context, id string) (*dto.UserResponse, error) {
	user, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return toUserResponse(user), nil
}

func (s *userService) UpdateUserStatus(ctx context.Context, actorID, targetID string, isActive bool, ip, ua string) error {
	if actorID == targetID && !isActive {
		return errors.New("cannot deactivate your own administrator account")
	}

	user, err := s.repo.GetByID(ctx, targetID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}

	if (user.RoleID == SuperAdminRoleID || user.ID == DesignatedSuperAdminID) && !isActive {
		return errors.New("cannot deactivate or suspend the designated Super Administrator account")
	}

	oldStatus := user.IsActive
	user.IsActive = isActive
	if isActive {
		user.Status = model.StatusActive
	} else {
		user.Status = model.StatusDisabled
	}

	if err := s.repo.Update(ctx, user); err != nil {
		return err
	}

	s.auditService.LogAction(ctx, &actorID, "UPDATE_USER_STATUS", "users", targetID,
		map[string]interface{}{"is_active": oldStatus},
		map[string]interface{}{"is_active": isActive},
		ip, ua,
	)

	return nil
}

func (s *userService) UpdateUserRole(ctx context.Context, actorID, targetID string, newRoleID int, ip, ua string) error {
	if actorID == targetID {
		return errors.New("cannot change your own role")
	}
	if newRoleID == SuperAdminRoleID {
		return errors.New("cannot assign Super Administrator role: only one designated Super Admin is allowed")
	}
	user, err := s.repo.GetByID(ctx, targetID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("user not found")
		}
		return err
	}
	if user.RoleID == SuperAdminRoleID || user.ID == DesignatedSuperAdminID {
		return errors.New("cannot modify the designated Super Administrator role")
	}
	oldRoleID := user.RoleID
	user.RoleID = newRoleID
	if err := s.repo.Update(ctx, user); err != nil {
		return err
	}
	s.auditService.LogAction(ctx, &actorID, "UPDATE_USER_ROLE", "users", targetID, map[string]int{"role_id": oldRoleID}, map[string]int{"role_id": newRoleID}, ip, ua)
	return nil
}

func (s *userService) GetRoles(ctx context.Context) ([]model.Role, error) {
	return s.repo.GetRoles(ctx)
}

func toUserResponse(u *model.User) *dto.UserResponse {
	return &dto.UserResponse{
		ID:            u.ID,
		RoleID:        u.RoleID,
		RoleName:      u.Role.Name,
		Username:      u.Username,
		Email:         u.Email,
		FirstName:     u.FirstName,
		LastName:      u.LastName,
		Phone:         u.Phone,
		Department:    u.Department,
		Status:        u.Status,
		IsActive:      u.IsActive,
		EmailVerified: u.EmailVerified,
		VerifiedAt:    u.VerifiedAt,
		CreatedAt:     u.CreatedAt,
	}
}

// ChangeOwnPassword replaces the signed-in user's password after checking the current one.
func (s *userService) ChangeOwnPassword(ctx context.Context, userID string, req *dto.ChangeOwnPasswordRequest, ip, ua string) error {
	if userID == "" {
		return errors.New("authenticated user identity is required")
	}
	if req.NewPassword != req.ConfirmPassword {
		return errors.New("new password and confirmation do not match")
	}
	if len(req.NewPassword) < 8 {
		return errors.New("new password must be at least 8 characters long")
	}
	if len(req.NewPassword) > 72 {
		return errors.New("new password must be at most 72 characters long")
	}

	user, err := s.repo.GetByID(ctx, userID)
	if err != nil || user == nil {
		return errors.New("user not found")
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.CurrentPassword)) != nil {
		return ErrWrongCurrentPassword
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.NewPassword)) == nil {
		return errors.New("new password must be different from your current password")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), 10)
	if err != nil {
		return fmt.Errorf("failed to hash password: %w", err)
	}
	if err := s.repo.UpdatePassword(ctx, userID, string(hash)); err != nil {
		return fmt.Errorf("failed to update password: %w", err)
	}
	s.auditService.LogAction(ctx, &userID, "CHANGE_OWN_PASSWORD", "users", userID, nil, nil, ip, ua)
	return nil
}

// ErrWrongCurrentPassword is returned when the current password does not match.
var ErrWrongCurrentPassword = errors.New("current password is incorrect")
