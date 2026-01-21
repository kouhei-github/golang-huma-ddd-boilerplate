package external

import (
	"errors"
	"time"
	"your-girlfriend-golang/internal/domain/interface/external"
	"your-girlfriend-golang/internal/utils"

	"github.com/golang-jwt/jwt/v5"
)

const (
	// アクセストークンの有効期限: 24時間
	accessTokenExpiry = 24 * time.Hour
	// リフレッシュトークンの有効期限: 7日間
	refreshTokenExpiry = 7 * 24 * time.Hour
)

type SelfJwtAuth struct {
	jwtSecret []byte
}

func NewSelfJwtAuth(config utils.EnvConfig) *SelfJwtAuth {
	return &SelfJwtAuth{jwtSecret: []byte(config.GetJwtSecret())}
}

func (ja *SelfJwtAuth) GenerateToken(userID string) (string, error) {
	return ja.generateTokenWithExpiry(userID, accessTokenExpiry, "access")
}

func (ja *SelfJwtAuth) GenerateRefreshToken(userID string) (string, error) {
	return ja.generateTokenWithExpiry(userID, refreshTokenExpiry, "refresh")
}

func (ja *SelfJwtAuth) GenerateTokenPair(userID string) (*external.TokenPair, error) {
	accessToken, err := ja.GenerateToken(userID)
	if err != nil {
		return nil, err
	}

	refreshToken, err := ja.GenerateRefreshToken(userID)
	if err != nil {
		return nil, err
	}

	return &external.TokenPair{
		AccessToken:           accessToken,
		RefreshToken:          refreshToken,
		AccessTokenExpiresIn:  int64(accessTokenExpiry.Seconds()),
		RefreshTokenExpiresIn: int64(refreshTokenExpiry.Seconds()),
	}, nil
}

func (ja *SelfJwtAuth) generateTokenWithExpiry(userID string, expiry time.Duration, tokenType string) (string, error) {
	now := time.Now()
	expirationTime := now.Add(expiry)

	// クレームを作成
	claims := &external.Claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now),
			Issuer:    "todo-ai-app",
			Subject:   userID,
			ID:        tokenType, // トークンタイプを識別するためにJTIを使用
		},
	}

	// トークンを生成して署名
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// 署名されたトークン文字列を取得
	tokenString, err := token.SignedString(ja.jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func (ja *SelfJwtAuth) ValidateToken(tokenString string) (*external.Claims, error) {
	// トークンをパースして検証
	token, err := jwt.ParseWithClaims(
		tokenString,
		&external.Claims{},
		func(token *jwt.Token) (interface{}, error) {
			// 署名方式の検証
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, errors.New("unexpected signing method")
			}
			return ja.jwtSecret, nil
		},
	)

	if err != nil {
		return nil, err
	}

	// クレームを取得して検証
	if claims, ok := token.Claims.(*external.Claims); ok && token.Valid {
		// 追加の検証ロジックをここに実装
		// 例：ブラックリストチェックなど
		return claims, nil
	}

	return nil, errors.New("invalid token")
}
