package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"strings"
	"time"

	"tendersecure/internal/modules/identidad/domain"
	"tendersecure/internal/modules/identidad/repository"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type IdentidadService struct {
	repo *repository.IdentidadRepository
	ttl  time.Duration
}

func NewIdentidadService(repo *repository.IdentidadRepository, ttl time.Duration) *IdentidadService {
	return &IdentidadService{repo: repo, ttl: ttl}
}

func (s *IdentidadService) Register(ctx context.Context, email, password, first, last, oname, orut string) (domain.User, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return domain.User{}, err
	}

	fullName := strings.TrimSpace(first + " " + last)
	return s.repo.CreateUserWithCompany(ctx, email, string(hash), fullName, orut, oname, domain.Admin)
}

func (s *IdentidadService) Login(ctx context.Context, email, password string) (domain.User, string, error) {
	rec, err := s.repo.GetAuthByEmail(ctx, email)
	if err != nil || !rec.Active || rec.Role == nil {
		return domain.User{}, "", domain.ErrInvalidCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(rec.PasswordHash), []byte(password)) != nil {
		return domain.User{}, "", domain.ErrInvalidCredentials
	}

	user := rec.User
	user.Role = *rec.Role

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return domain.User{}, "", err
	}
	token := hex.EncodeToString(tokenBytes)
	sum := sha256.Sum256([]byte(token))

	if err := s.repo.CreateSession(ctx, user.ID, user.CompanyID, user.Role, sum[:], time.Now().Add(s.ttl)); err != nil {
		return domain.User{}, "", err
	}

	return user, token, nil
}

func (s *IdentidadService) ListUsers(ctx context.Context) ([]domain.User, error) {
	return s.repo.ListUsers(ctx)
}

func (s *IdentidadService) GetUserByID(ctx context.Context, id string) (domain.User, error) {
	parsedID, err := uuid.Parse(strings.TrimSpace(id))
	if err != nil {
		return domain.User{}, domain.ErrInvalidInput
	}
	return s.repo.GetUserByID(ctx, parsedID.String())
}
