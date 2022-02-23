package services

import (
	"fmt"
	"os"
	"strings"

	"gitlab.com/barcos.co/gocore/constants"
	"gitlab.com/barcos.co/gocore/errors"
	"gitlab.com/barcos.co/gocore/factory"
	"gitlab.com/barcos.co/gocore/helpers"
	"gitlab.com/barcos.co/gocore/interfaces"
	"gitlab.com/barcos.co/gocore/logger"
	"gitlab.com/barcos.co/gocore/models"
	"gitlab.com/barcos.co/gocore/models/json"

	"github.com/gin-gonic/gin"
)

const prefix = "Auth Service"

var domain = os.Getenv(constants.DOMAIN_ENV)

type AuthService struct {
	models.AstractService
	authController interfaces.IAuthController
}

func NewAuthService() *AuthService {
	authService := AuthService{}
	authService.SetName("Auth Service")
	return &authService
}

func (service *AuthService) GetAuthController() interfaces.IAuthController {
	return service.authController
}

func (service *AuthService) SetAuthController(authController interfaces.IAuthController) {
	service.authController = authController
}

func (service *AuthService) RegisterUserByEmail(payload json.AuthRegisterPayload) (*models.User, errors.Error) {

	var userId string
	var user *models.User
	var someErr errors.Error
	controller := service.GetAuthController()

	if controller.HasAuthRepository() {

		user, someErr = factory.NewUser(payload)
		if !someErr.IsNilError() {
			return nil, someErr
		}

		jwt, _ := helpers.NewNonAuthJWT(user.GetEmail())

		basePath := helpers.GetBaseServerPath()
		verifyPath := controller.GetVerifyAccountPath()
		verificationLink := fmt.Sprintf("%s%s?%s=%s", basePath, verifyPath, constants.VerificationTokenParam, jwt)

		mesagingPayload := *factory.NewRegisterMessagingPayload(user, verificationLink)

		userId, someErr = controller.GetAuthRepository().AddUser(user)
		if !someErr.IsNilError() {
			return nil, someErr
		}

		if controller.HasAuthMessagingService() {
			_, someErr = controller.GetAuthMessagingService().SendVerifyEmail(mesagingPayload)
		} else {
			logger.SLogInfof(prefix, "No messaging service provided")
			someErr.SetInternalServerError()
		}

		if !someErr.IsNilError() {
			return nil, someErr
		}

		user.ID = userId
		someErr.SetNilError()

	} else {
		someErr.SetNoAuthRepoError()
		logger.SLogInfof(prefix, "No auth repository provided")
	}

	return user, someErr
}

func (service *AuthService) VerifyUserEmail(payload json.AuthVerficationPayload) errors.Error {
	var someErr errors.Error
	return someErr.SetNilError()
}

func (service *AuthService) AuthenticateUser(email string, password string) (*json.AuthToken, errors.Error) {

	var err error
	var someErr errors.Error

	var expiresIn float64
	var user *models.User
	var accessToken, refreshToken string

	controller := service.GetAuthController()

	someErr.SetUnauthorized()

	user, someErr = controller.GetAuthRepository().FindUser(email)
	if !someErr.IsNilError() {
		return nil, someErr
	}

	// if user != nil && !user.IsVerified() {
	// 	someErr.SetForbidden()
	// 	someErr.BukyErrorCode = errors.EmailValidationNeededErr
	// 	return resPayload, nil, someErr
	// }

	if !helpers.ComparePasswords(user.Password, password) {
		return nil, someErr
	}

	// if !withPassword {
	// 	user.Password = ""
	// }

	// if !withToken {
	// 	someErr.SetNilError()
	// 	return resPayload, user, someErr
	// }

	accessToken, expiresIn, err = helpers.NewAccessJWT(factory.NewJWTClaims(user))
	if err != nil {
		someErr.SetInternalServerError()
		return nil, someErr
	}

	refreshToken, err = helpers.NewRefreshJWT(user.GetID(), user.GetEmail())
	if err != nil {
		someErr.SetInternalServerError()
		return nil, someErr
	}

	return factory.NewAuthToken(accessToken, expiresIn, refreshToken), someErr.SetNilError()
}

// TODO -> the user can reset a pwd by clicking a btn. He/she recive an email with a comfirmation link
// on that link he could create another password
// -> send email for restet
func (service *AuthService) ResetUserPassword(email string) errors.Error {
	var someErr errors.Error
	return someErr.SetNilError()
}

// verify token and so change pwd
func (service *AuthService) ChangeUserPassword(payload json.AuthChangeUserPasswordPayload) errors.Error {
	var someErr errors.Error
	return someErr.SetNilError()
}

// ValidateAPIKey func
func (s *AuthService) ValidateAPIKey(knowAPIKeys []string) gin.HandlerFunc {
	return func(c *gin.Context) {
		var someErr errors.Error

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
		// 	c.JSON(err.ErrorCode, err.JSON())
		// 	return
		// }

		c.AbortWithStatusJSON(someErr.HttpErrorCode, someErr.JSON())
	}
}

// Authenticate auth an endpoint
func Authenticate() gin.HandlerFunc {
	return func(c *gin.Context) {
		var someErr errors.Error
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
