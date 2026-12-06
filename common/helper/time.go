package helper

import (
	"time"
)

// Asia/Jakarta
// Asia/Pontianak
// Asia/Makassar
// Asia/Jayapura
// type Time struct {
// 	config config.Config
// }

// ----------------------------------------------------------------------------------------------- baru ini
const timeServerLocation = "Asia/Jakarta" // viper.GetString("app.location")

func TimeNow() time.Time {
	timeLocUse := timeServerLocation
	loc, _ := time.LoadLocation(timeLocUse)
	now := time.Now().In(loc)
	return now
}

func TimeNowUnix(typeNano string) int64 { // https://gosamples.dev/unix-time/
	var response int64

	switch typeNano {
	case "Unix":
		response = TimeNow().Unix()
	case "UnixMilli":
		response = TimeNow().UnixMilli()
	case "UnixMicro":
		response = TimeNow().UnixMicro()
	case "UnixNano":
		response = TimeNow().UnixNano()
	default:
		response = TimeNow().Unix()
	}

	return response
}

func TimeRfc3339() string {
	timeNow := TimeNow()
	timeUse := timeNow.Format(time.RFC3339)
	return timeUse
}
