package helpers

import (
	"reflect"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"
)

func RegisterCustomsValidators() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(bukyCustomTagNameFunc)
		// v.RegisterValidation("bukyGender", bukyGender)
		// v.RegisterValidation("bukyMobilePhone", bukyMobilePhone)
		v.RegisterValidation("gocorePassword", gocorePassword)
		// v.RegisterValidation("objectID", objectID)

	}
}

func bukyCustomTagNameFunc(fld reflect.StructField) string {
	return fld.Tag.Get("json")
}

// var objectID validator.Func = func(fl validator.FieldLevel) bool {
//     isValid := false
//     if someobjectID, ok := fl.Field().Interface().(primitive.ObjectID); ok {
//         _, someErr := helpers.VerifyObjectIDs(someobjectID.Hex())
//         isValid = someErr.IsNilError()
//     }
//     return isValid
// }

// var bukyGender validator.Func = func(fl validator.FieldLevel) bool {
//     isValid := false
//     if gender, ok := fl.Field().Interface().(constants.BukyUserGender); ok {
//         var anyUser models.BukyUser
//         if err := anyUser.SetGender(gender); err == nil {
//             isValid = true
//         }
//     }

//     return isValid
// }

var gocorePassword validator.Func = func(fl validator.FieldLevel) bool {
	isValid := false
	if password, ok := fl.Field().Interface().(string); ok {
		if len(password) > 7 {
			isValid = true
		}
	}

	return isValid
}
