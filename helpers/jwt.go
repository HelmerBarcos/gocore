package helpers

import (
	"os"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/gin-gonic/gin"
	"gitlab.com/barcos.co/gocore/constants"
)

type SigningMethodType = *jwt.SigningMethodHMAC

// JWTClaims Claims defines jwt claims
type JWTClaims struct {
	Email     string   `json:"email,omitempty"`
	FirstName string   `json:"first_name,omitempty"`
	LastName  string   `json:"last_name,omitempty"`
	Scopes    []string `json:"scopes,omitempty"`
	jwt.StandardClaims
}

const RefreshTokenDuration = 7 * 24 * time.Hour
const AccessTokenDefaultDuration = 5 * time.Minute
const AccessTokenDefaultDurationDEBUGMode = 5 * time.Hour
const NonAuthTokenDefaultDuration = 48 * time.Hour
const DefaultRefreshTokenRemainingTime = 24 * time.Hour

var AuthJWTSecretBytes = []byte(os.Getenv(constants.AUTH_JWT_SECRET_ENV))
var SigningMethod SigningMethodType = jwt.SigningMethodHS256

// GenerateJWT handles generation of a jwt code
// duration default -> 5 Minutes
func GenerateAccessJWT(userID string, email string,
	firstName string, lastName string, scopes []string, duration ...time.Duration) (string, int, error) {
	claims := &JWTClaims{
		StandardClaims: getStandardClaims(userID, duration...),
		Email:          email,
		FirstName:      firstName,
		LastName:       lastName,
	}

	if len(scopes) > 0 {
		claims.Scopes = scopes
	}

	token := jwt.NewWithClaims(SigningMethod, claims)
	tokenString, err := token.SignedString(AuthJWTSecretBytes)
	return tokenString, int(claims.ExpiresAt - claims.IssuedAt), err
}

// GenerateRefreshJWT generates a refresh token
func GenerateRefreshJWT(userID string, email string) (string, error) {
	claims := &JWTClaims{
		StandardClaims: getStandardClaims(userID, RefreshTokenDuration),
		Email:          email,
	}

	token := jwt.NewWithClaims(SigningMethod, claims)
	tokenString, err := token.SignedString(AuthJWTSecretBytes)
	return tokenString, err
}

func GenerateNonAuthJWT(email string) (string, error) {
	// Define token expiration time
	expirationTime := time.Now().Add(NonAuthTokenDefaultDuration)
	// expirationTime := time.Now().Add(5 * time.Second)

	// Define the payload and exp time
	claims := &JWTClaims{
		Email: email,
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: expirationTime.Unix(),
		},
	}

	// Generate token
	token := jwt.NewWithClaims(SigningMethod, claims)

	// Sign token with secret key encoding
	tokenString, err := token.SignedString(AuthJWTSecretBytes)
	return tokenString, err
}

// VerifyJWT verifies a JWT
func VerifyJWT(tokenString string, skipClaimsValidation bool) (bool, *jwt.Token, *JWTClaims, error) {
	claims := &JWTClaims{}
	parser := jwt.Parser{SkipClaimsValidation: skipClaimsValidation, ValidMethods: []string{SigningMethod.Name}}
	tkn, err := parser.ParseWithClaims(tokenString, claims, customKeyFunc)
	if err != nil {
		return false, tkn, claims, err
	}
	return tkn.Valid, tkn, claims, nil
}

// DecodeJWT handles decoding a jwt token
func DecodeJWT(tokenString string, skipClaimsValidation bool) (*jwt.Token, *JWTClaims, error) {
	_, tkn, claims, err := VerifyJWT(tokenString, skipClaimsValidation)
	if err != nil || !tkn.Valid {
		return tkn, claims, err
	}
	return tkn, claims, nil
}

func customKeyFunc(token *jwt.Token) (interface{}, error) {
	if _, ok := token.Method.(SigningMethodType); !ok {
		return nil, jwt.ErrSignatureInvalid
	}
	return AuthJWTSecretBytes, nil
}

func getStandardClaims(userID string, duration ...time.Duration) jwt.StandardClaims {
	jwtDuration := AccessTokenDefaultDuration
	issuedAt := time.Now()

	if gin.IsDebugging() {
		jwtDuration = AccessTokenDefaultDurationDEBUGMode
	}

	if len(duration) > 0 {
		jwtDuration = duration[0]
	}

	return jwt.StandardClaims{
		Subject: userID,
		/// TODO
		Issuer:    "barcos.co", //system.GetSystemConfigs().GetAppName(), // "", //system.GetAppName(),
		IssuedAt:  issuedAt.Unix(),
		ExpiresAt: issuedAt.Add(jwtDuration).Unix(),
	}
}
