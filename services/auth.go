package services

import (
	"fmt"
	"strings"

	"gitlab.com/barcos.co/gocore/constants"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/helpers"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/models"

	"github.com/gin-gonic/gin"
)

type AuthService struct {
	models.AstractService
	messagingService interfaces.IAuthMessagingService
}

func NewAuthService(messagingService interfaces.IAuthMessagingService) *AuthService {
	s := AuthService{messagingService: messagingService}
	s.SetName("Auth Service")
	return &s
}

func (s *AuthService) HasMessagingService() bool {
	return s.messagingService != nil
}

func (s *AuthService) GetMessagingService() interfaces.IAuthMessagingService {
	fmt.Println(s.messagingService)
	return s.messagingService
}

// ValidateAPIKey func
func (s *AuthService) ValidateAPIKey(knowAPIKeys []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var someErr errors.HttpError

		someErr.SetForbidden()
		primErr := fmt.Errorf("unauthorized api_key")
		someErr.PrimitiveErr = &primErr
		APIKey := c.GetHeader(constants.APIKeyHeader)

		if APIKey == "" {
			c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
			return
		}

		if isKnowAPIKey(knowAPIKeys, APIKey) {
			// ok known APIKey
			c.Set(constants.ReqAPIKey, APIKey)
			c.Next()
			return
		}

		// TODO -> add apikey validation for web clients or other clients
		// if APIKeyValid := router.CoreService.ValidateAPIKey(json.ApiKey); !APIKeyValid {
		// 	err.PrimitiveErr = fmt.Errorf("unauthorized api_key")
		// 	c.JSON(err.HttpErrorCode, err.JSON())
		// 	return
		// }

		c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
	}
}

// Authenticate auth an endpoint
func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var someErr errors.HttpError
		someErr.SetUnauthorized()

		// Fetch token from the headers
		requiredToken := c.GetHeader(constants.AuthorizationHeader)
		if len(requiredToken) == 0 {
			c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
			return
		}

		splittedToken := strings.SplitN(requiredToken, " ", 2)
		if len(splittedToken) != 2 || strings.ToLower(splittedToken[0]) != "bearer" {
			primErr := fmt.Errorf("wrong bearer token format on Authorization Header")
			someErr.PrimitiveErr = &primErr
			c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
			return
		}

		// Get email from encoded token
		jwtToken, claims, err := helpers.DecodeJWT(splittedToken[1], false)
		if err != nil {
			someErr.PrimitiveErr = &err
			c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
			return
		}

		// TODO
		// if _, err := helpers.VerifyObjectIDs(claims.Subject); !err.IsNilError() {
		// 	c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
		// 	return
		// }

		// Set the User variable so that we can easily retrieve from other middlewares
		// c.Set("User", result)
		c.Set(constants.ReqJWTKey, jwtToken)
		c.Set(constants.ReqClaimsKey, claims)

		// Call the next middlware
		c.Next()
	}
}

func isKnowAPIKey(knowKeys []string, apiKey string) bool {
	for _, key := range knowKeys {
		if key == apiKey {
			return true
		}
	}
	return false
}
