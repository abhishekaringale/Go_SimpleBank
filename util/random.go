package util

import (
	// Modern Go (1.22+) math/rand/v2 auto-seeds securely at startup (replaces deprecated rand.Seed from Go <1.20).
	"math/rand/v2"
	"strings"
)

// Unexported (lowercase) constant: visible only inside package util; exported functions start with Uppercase.
const alphabet = "abcdefghijklmnopqrstuvwxyz"

// RandomInt generates a random integer between min and max (inclusive).
func RandomInt(min, max int64) int64 {
	return min + rand.Int64N(max-min+1)
}

// RandomString generates a random string of length n.
// Uses strings.Builder + WriteByte (O(1) amortized append) instead of `+` in a loop (which copies immutable strings).
func RandomString(n int) string {
	var sb strings.Builder
	k := len(alphabet)

	for i := 0; i < n; i++ {
		c := alphabet[rand.IntN(k)]
		sb.WriteByte(c)
	}

	return sb.String()
}

// RandomOwner generates a random owner name.
func RandomOwner() string {
	return RandomString(6)
}

// RandomMoney generates a random amount of money.
func RandomMoney() int64 {
	return RandomInt(0, 1000)
}

// RandomCurrency generates a random currency code.
func RandomCurrency() string {
	currencies := []string{"EUR", "USD", "CAD"}
	n := len(currencies)
	return currencies[rand.IntN(n)]
}
