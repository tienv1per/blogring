package services

import (
	"errors"
	"time"

	"github.com/blogring/backend/internal/config"
	"github.com/blogring/backend/internal/models"
	"github.com/golang-jwt/jwt/v5"
	"gorm.io/gorm"
)

type AuthService struct {
	db     *gorm.DB
	jwtCfg *config.JWTConfig
}

func NewAuthService(db *gorm.DB, jwtCfg *config.JWTConfig) *AuthService {
	return &AuthService{db: db, jwtCfg: jwtCfg}
}

type JWTClaims struct {
	AdminID  uint64 `json:"admin_id"`
	Username string `json:"username"`
	Role     string `json:"role"`
	jwt.RegisteredClaims
}

func (s *AuthService) Login(username, password string) (*models.LoginResponse, error) {
	var admin models.Admin
	if err := s.db.Where("username = ?", username).First(&admin).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid credentials")
		}
		return nil, err
	}

	if !admin.CheckPassword(password) {
		return nil, errors.New("invalid credentials")
	}

	token, err := s.GenerateToken(&admin)
	if err != nil {
		return nil, err
	}

	return &models.LoginResponse{
		Token: token,
		Admin: admin,
	}, nil
}

func (s *AuthService) GenerateToken(admin *models.Admin) (string, error) {
	claims := JWTClaims{
		AdminID:  admin.ID,
		Username: admin.Username,
		Role:     admin.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(s.jwtCfg.ExpireHour) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(s.jwtCfg.Secret))
}

func (s *AuthService) ValidateToken(tokenString string) (*JWTClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &JWTClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(s.jwtCfg.Secret), nil
	})

	if err != nil {
		return nil, err
	}

	claims, ok := token.Claims.(*JWTClaims)
	if !ok || !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}

func (s *AuthService) CreateAdmin(req *models.CreateAdminRequest) (*models.Admin, error) {
	var existing models.Admin
	if err := s.db.Where("username = ?", req.Username).First(&existing).Error; err == nil {
		return nil, errors.New("username already exists")
	}

	admin := &models.Admin{
		Username:    req.Username,
		DisplayName: req.DisplayName,
	}

	if req.Bio != "" {
		admin.Bio = &req.Bio
	}

	if err := admin.SetPassword(req.Password); err != nil {
		return nil, err
	}

	if err := s.db.Create(admin).Error; err != nil {
		return nil, err
	}

	return admin, nil
}

func (s *AuthService) ListAdmins() ([]models.Admin, error) {
	var admins []models.Admin
	if err := s.db.Find(&admins).Error; err != nil {
		return nil, err
	}
	return admins, nil
}

func (s *AuthService) GetAdminByID(id uint64) (*models.Admin, error) {
	var admin models.Admin
	if err := s.db.First(&admin, id).Error; err != nil {
		return nil, err
	}
	return &admin, nil
}
