package utils

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateBookingReference() string {
    const chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789"
    b := make([]byte, 5)
    for i := range b {
        b[i] = chars[rand.Intn(len(chars))]
    }
    return fmt.Sprintf("APT-%s-%s", time.Now().Format("20060102"), string(b))
}