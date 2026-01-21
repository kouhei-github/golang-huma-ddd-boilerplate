package external

import "github.com/golang-jwt/jwt/v5"

// Claims カスタムクレーム構造体の定義
type Claims struct {
	UserID string `json:"user_id"`
	jwt.RegisteredClaims
}

// TokenPair アクセストークンとリフレッシュトークンのペア
type TokenPair struct {
	AccessToken           string
	RefreshToken          string
	AccessTokenExpiresIn  int64 // 秒数
	RefreshTokenExpiresIn int64 // 秒数
}

type JwtToken interface {
	GenerateToken(userID string) (string, error)
	GenerateTokenPair(userID string) (*TokenPair, error)
	GenerateRefreshToken(userID string) (string, error)
	ValidateToken(tokenString string) (*Claims, error)
}
