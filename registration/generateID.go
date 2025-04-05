package registration

import (
	"math/rand"
	"time"
)

func GenarateID() string {
	rand.Seed(time.Now().UTC().UnixNano())
	result := make([]byte, 16)
	for i := range result {
		charsID := "abcdefgh0123456789"
		result[i] = charsID[rand.Intn(len(charsID))]
	}
	return string(result)
}
