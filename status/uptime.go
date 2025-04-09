package status

//Written by Katharina

import "time"

var startTime = time.Now()

func UptimeSeconds() int64 {
	return int64(time.Since(startTime).Seconds())

}
