package helpers

import (
	"fmt"
	"log"
	"net"

	"gitlab.com/barcos.co/gocore"
)

func GetBaseServerPath() string {
	protocol := fmt.Sprintf("https://%s", gocore.GetSystemConfigs().GetDomain())

	if gocore.GetSystemConfigs().IsDebugMode() {
		protocol = fmt.Sprintf("http://%s:%s", string(GetOutboundIP()), gocore.GetSystemConfigs().GetPort())
	}

	return protocol
}

// Get preferred outbound ip of this machine
func GetOutboundIP() net.IP {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)

	return localAddr.IP
}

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
