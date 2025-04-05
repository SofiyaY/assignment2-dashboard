package registration

import "time"

func TimeStamp() string {
	return time.Now().Format("20060102 15:04")
}
