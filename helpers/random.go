package helpers

// import (
// 	"gitlab.com/buky.co/core/errors"

// 	"github.com/chidiwilliams/flatbson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func FlatObject(updateData interface{}) (map[string]interface{}, errors.BukyError) {
// 	var someErr errors.BukyError
// 	flat, err := flatbson.Flatten(updateData)
// 	if err != nil {
// 		someErr.SetInternalServerError()
// 		return nil, someErr
// 	}

// 	someErr.SetNilError()
// 	return flat, someErr
// }
