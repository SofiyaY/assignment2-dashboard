package status

//Written by Katharina

import (
	"net/http"
	"time"
)

func PingURL(url string) int {
	client := &http.Client{Timeout: time.Second * 3}
	resp, err := client.Get(url)
	if err != nil {
		return 0
	}

	defer resp.Body.Close()
	return resp.StatusCode
}
