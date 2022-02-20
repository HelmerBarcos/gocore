package errors

import (
	"fmt"
	"net/http"
)

const (
	// JWTExpiredErr            = errors.Code("JWT_EXPIRED")
	// AuthNeededErr            = errors.Code("AUTH_NEEDED")
	UserDontExistErr   = Code("USER_DONT_EXIST")
	RegisteredEmailErr = Code("REGISTERED_EMAIL")
	// EmailValidationNeededErr = errors.Code("EMAIL_VALIDATION_NEEDED")
)

// AuthError struct
type AuthError struct {
	Error
}

// StatusUnauthorized function for 401 HTTP error code
// func (e *AuthError) SetUnauthorized(err ...error) {
// 	if errors.IsEmptyErrArr(err...) {
// 		err = make([]error, 1)
// 		err[0] = fmt.Errorf("authentication needed")
// 	}
// 	e.ErrorCode = AuthNeededErr
// 	e.HttpErrorCode = http.StatusUnauthorized
// 	e.PrimitiveErr = &err[0]
// }

// NewAuthError geneartes an error for the gin Ctx
func NewAuthError() AuthError {
	var someError AuthError
	someError.SetNilError()
	return someError
}

// SetNilError function for nil error on Error
func (e *AuthError) SetNilError() *AuthError {
	e.Error.SetNilError()
	return e
}

// IsNilError function to comprove nil error on Error
func (e *AuthError) IsNilError() bool {
	return e.Error.IsNilError()
}

// SetUserDontExistError function for 404 HTTP error code
func (e *AuthError) SetUserDontExistError(filter string, err ...error) {

	if IsEmptyErrArr(err...) {
		err = make([]error, 1)
		err[0] = fmt.Errorf("user %v dont exist", filter)
	}
	e.ErrorCode = UserDontExistErr
	e.HttpErrorCode = http.StatusNotFound
	e.PrimitiveErr = &err[0]
}

// SetUserAlreadyExistError function for 404 HTTP error code
func (e *AuthError) SetUserAlreadyExistError(filter string, err ...error) {
	if IsEmptyErrArr(err...) {
		err = make([]error, 1)
		err[0] = fmt.Errorf("user %v already exist", filter)
	}
	e.ErrorCode = RegisteredEmailErr
	e.HttpErrorCode = http.StatusForbidden
	e.PrimitiveErr = &err[0]
}

// // SetDocumentWithIDDontExistError function for 404 HTTP error code
// func (e *Error) SetDocumentWithIDDontExistError(filter string, err ...error) {
// 	if errors.IsEmptyErrArr(err...) {
// 		err = make([]error, 1)
// 		err[0] = fmt.Errorf("document with _id %v dont exist", filter)
// 	}
// 	e.ErrorCode = DocumentDontExistErr
// 	e.HttpErrorCode = http.StatusNotFound
// 	e.PrimitiveErr = &err[0]
// }

// // SetDocumentDontExistError function for 404 HTTP error code
// func (e *Error) SetDocumentDontExistError(err ...error) {
// 	if errors.IsEmptyErrArr(err...) {
// 		err = make([]error, 1)
// 		err[0] = fmt.Errorf("document dont exist")
// 	}
// 	e.ErrorCode = DocumentDontExistErr
// 	e.HttpErrorCode = http.StatusNotFound
// 	e.PrimitiveErr = &err[0]
// }

// // SetDocumentAlreadyExistError function for 400 HTTP error code
// func (e *Error) SetDocumentAlreadyExistError(err ...error) {
// 	if errors.IsEmptyErrArr(err...) {
// 		err = make([]error, 1)
// 		err[0] = fmt.Errorf("document already exist")
// 	}
// 	e.ErrorCode = DocumentAlreadyExistErr
// 	e.HttpErrorCode = http.StatusBadRequest
// 	e.PrimitiveErr = &err[0]
// }
