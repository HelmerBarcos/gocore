package helpers

import gonanoid "github.com/matoous/go-nanoid/v2"

const DefaultRandomStringLength = 14

func GenerateShortRandomString(length ...int) (string, error) {
	strLegtn := DefaultRandomStringLength
	if len(length) > 0 {
		strLegtn = length[0]
	}
	code, err := gonanoid.New(strLegtn)
	if err != nil {
		return "", err
	}

	return code, nil
}
