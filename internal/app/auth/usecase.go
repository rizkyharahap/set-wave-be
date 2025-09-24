package auth

import (
	"context"
	"errors"
	"log/slog"
	"strings"
	"time"

	"github.com/rizkyharahap/swimo-api/config"
	"github.com/rizkyharahap/swimo-api/internal/app/auth/dto"
	"github.com/rizkyharahap/swimo-api/internal/app/auth/entity"
	"github.com/rizkyharahap/swimo-api/pkg/security"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrGuestDisabled = errors.New("guest sign in disabled")
	ErrGuestLimited  = errors.New("guest sign in rate limited")
	ErrLocked        = errors.New("account locked")
)

type AuthUsecase interface {
	SignUp(ctx context.Context, req dto.SignUpRequest) error
	SignIn(ctx context.Context, req dto.SignInRequest, userAgent *string) (*dto.SignInResponse, error)
	SignInGuest(ctx context.Context, userAgent *string) (*dto.SignInGuestResponse, error)
}

type authUsecase struct {
	cfg      *config.Config
	pool     *pgxpool.Pool
	authRepo AuthRepository
}

func NewAuthUsecase(cfg *config.Config, pool *pgxpool.Pool, authRepo AuthRepository) AuthUsecase {
	return &authUsecase{cfg, pool, authRepo}
}

func (uc *authUsecase) SignUp(ctx context.Context, req dto.SignUpRequest) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	// Transaction Start
	tx, err := uc.pool.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Create account
	email := strings.TrimSpace(strings.ToLower(req.Email))

	accountID, err := uc.authRepo.CreateAccount(ctx, tx, email, string(hash))
	if err != nil {
		slog.Warn("signup: create account failed, rolling back", slog.String("email", email), slog.String("err", err.Error()))
		return err
	}

	// Create user profile
	user := req.ToUserEntity(accountID)

	_, err = uc.authRepo.CreateUser(ctx, tx, user)
	if err != nil {
		slog.Warn("signup: create user failed, rolling back", slog.String("account_id", accountID), slog.String("err", err.Error()))
		return err // tx rollback by defer
	}

	// Commit transaction
	if err := tx.Commit(ctx); err != nil {
		slog.Error("signup: commit transaction failed", slog.String("email", email), slog.String("err", err.Error()))
		return err
	}

	slog.Info("signup success", slog.String("email", email))
	return nil
}

func (uc *authUsecase) SignIn(ctx context.Context, req dto.SignInRequest, userAgent *string) (*dto.SignInResponse, error) {
	email := strings.TrimSpace(strings.ToLower(req.Email))

	auth, err := uc.authRepo.GetAuthByEmail(ctx, email)
	if err != nil {
		return nil, err
	}

	if auth.IsLocked {
		return nil, ErrLocked
	}

	if err = auth.ComparePassword(req.Password); err != nil {
		return nil, err
	}

	// Create session with refresh token
	session, err := entity.NewSession(uc.cfg, userAgent, &auth.AccountID)
	if err != nil {
		return nil, err
	}

	sessionId, err := uc.authRepo.CreateUserSession(ctx, session)
	if err != nil {
		return nil, err
	}

	accessToken, exp, err := security.NewAccessToken(uc.cfg.Auth.JWTSecret, "user", auth.AccountID, sessionId, uc.cfg.Auth.JWTAccessTTL)
	if err != nil {
		return nil, err
	}

	return &dto.SignInResponse{
		Name:         auth.Name,
		Weight:       auth.WeightKG,
		Height:       auth.HeightCM,
		Age:          auth.AgeYears,
		Email:        auth.Email,
		Token:        accessToken,
		RefreshToken: *session.RefreshTokenHash,
		ExpiresInMs:  time.Until(exp).Milliseconds(),
	}, nil
}

func (uc *authUsecase) SignInGuest(ctx context.Context, userAgent *string) (*dto.SignInGuestResponse, error) {
	if !uc.cfg.Auth.GuestEnabled {
		return nil, ErrGuestDisabled
	}

	if uc.cfg.Auth.GuestRatePerMinute > 0 {
		since := time.Now().UTC().Add(-1 * time.Minute)
		if cnt, err := uc.authRepo.CountRecentGuestByUsertAgent(ctx, userAgent, &since); err == nil && cnt >= uc.cfg.Auth.GuestRatePerMinute {
			return nil, ErrGuestLimited
		}
	}

	// Create session with refresh token
	session, err := entity.NewSession(uc.cfg, userAgent, nil)
	if err != nil {
		return nil, err
	}

	sessionId, err := uc.authRepo.CreateGuestSession(ctx, session)
	if err != nil {
		return nil, err
	}

	access, exp, err := security.NewAccessToken(uc.cfg.Auth.JWTSecret, "guest", "", sessionId, uc.cfg.Auth.JWTAccessTTL)
	if err != nil {
		return nil, err
	}

	return &dto.SignInGuestResponse{
		Weight:       nil,
		Height:       nil,
		Age:          nil,
		Token:        access,
		RefreshToken: *session.RefreshTokenHash,
		ExpiresInMs:  time.Until(exp).Milliseconds(),
	}, nil
}
