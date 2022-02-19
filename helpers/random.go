package helpers

// import (
// 	"gitlab.com/buky.co/core/errors"

// 	"github.com/chidiwilliams/flatbson"
// 	"go.mongodb.org/mongo-driver/bson/primitive"
// )

// func VerifyObjectIDs(ids ...string) ([]*primitive.ObjectID, errors.BukyError) {
// 	var someErr errors.BukyError
// 	result := []*primitive.ObjectID{}
// 	for _, id := range ids {
// 		objectID, err := primitive.ObjectIDFromHex(id)
// 		if err != nil || objectID.IsZero() {
// 			someErr.SetBadRequest()
// 			someErr.PrimitiveErr = &err
// 			return nil, someErr
// 		}
// 		result = append(result, &objectID)
// 	}

// 	someErr.SetNilError()
// 	return result, someErr
// }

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
