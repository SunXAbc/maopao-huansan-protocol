package main

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
	"testing"
)

func TestPasswordPolicy(t *testing.T) {
	for _, pw := range []string{"abcd1234", "ABCDEF12", "a1234567", "123!abcd", "中abc1234", strings.Repeat("a", 255) + "1"} {
		if err := validatePassword(pw); err != nil {
			t.Fatal("expected valid password:", err)
		}
	}
	for _, pw := range []string{"", "abc1234", "12345678", "abcdefgh", "ABCDEFGH", "八八八八八八八1", "abcd１２３４", " abcd1234", "abcd1234 ", strings.Repeat("b", 256) + "2"} {
		if err := validatePassword(pw); err == nil {
			t.Fatal("invalid password accepted")
		}
	}
	for i := 0; i < 500; i++ {
		pw := temporaryPassword()
		if len(pw) != 18 || validatePassword(pw) != nil {
			t.Fatal("temporary password does not match policy")
		}
	}
}
func TestLegacyPasswordLogin(t *testing.T) {
	// Old versions allowed passwords without a digit. These must still verify.
	pw := "previouslyvalid"
	salt := make([]byte, 16)
	rand.Read(salt)
	encode := base64.RawStdEncoding.EncodeToString
	hash := "argon2id-v1$" + encode(salt) + "$" + encode(derive(pw, salt))
	if !matches(hash, pw) || validatePassword(pw) == nil {
		t.Fatal("login must remain independent of the new password policy")
	}
}
