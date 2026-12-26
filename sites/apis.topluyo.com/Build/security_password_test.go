package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHashUserPassArgon2id(t *testing.T) {
	h1 := hash_user_pass("P@ssword123!")
	h2 := hash_user_pass("P@ssword123!")

	if !strings.HasPrefix(h1, "$argon2id$v=19$") {
		t.Fatalf("expected argon2id PHC prefix, got %q", h1)
	}
	if len(h1) > 255 {
		t.Fatalf("hash length %d exceeds user.pass varchar(255) column", len(h1))
	}
	if h1 == h2 {
		t.Fatalf("expected unique random salt per hash")
	}

	ok, needsUpgrade := verify_user_pass("P@ssword123!", h1)
	if !ok || needsUpgrade {
		t.Fatalf("expected argon2id verification success without upgrade, got ok=%v needsUpgrade=%v", ok, needsUpgrade)
	}

	ok, needsUpgrade = verify_user_pass("WrongPass123!", h1)
	if ok || needsUpgrade {
		t.Fatalf("expected wrong password rejection, got ok=%v needsUpgrade=%v", ok, needsUpgrade)
	}
}

func TestLegacyMD5VerifyAndUpgradeToArgon2id(t *testing.T) {
	origSalt := USER_PASS_SALT
	t.Cleanup(func() { USER_PASS_SALT = origSalt })

	cases := []struct {
		name      string
		envSalt   string
		legacyKey string
	}{
		{name: "salted_md5", envSalt: "randomSalt123456", legacyKey: "randomSalt123456"},
		{name: "unsalted_md5_with_salt_configured", envSalt: "randomSalt123456", legacyKey: ""},
		{name: "unsalted_md5_without_salt", envSalt: "", legacyKey: ""},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			USER_PASS_SALT = tc.envSalt
			plain := "EskiHesap!2026"
			stored := legacy_md5_user_pass(plain, tc.legacyKey)

			if ok, _ := verify_user_pass("YanlisParola!2026", stored); ok {
				t.Fatalf("wrong password matched legacy MD5 hash")
			}

			persisted := stored
			ok, upgraded, err := verifyAndUpgradePassword(plain, stored, func(newHash string) error {
				persisted = newHash
				return nil
			})
			if err != nil {
				t.Fatalf("unexpected persist error: %v", err)
			}
			if !ok || !upgraded {
				t.Fatalf("expected legacy MD5 match and upgrade, got ok=%v upgraded=%v", ok, upgraded)
			}
			if !strings.HasPrefix(persisted, "$argon2id$v=19$") {
				t.Fatalf("expected upgraded hash to use argon2id, got %q", persisted)
			}
			if len(persisted) > 255 {
				t.Fatalf("upgraded hash length %d exceeds varchar(255)", len(persisted))
			}

			// Subsequent login must verify directly against Argon2id without another upgrade.
			ok2, upgraded2, err2 := verifyAndUpgradePassword(plain, persisted, func(string) error {
				t.Fatalf("persist should not be called again after upgrade")
				return nil
			})
			if err2 != nil || !ok2 || upgraded2 {
				t.Fatalf("expected post-upgrade login ok=true upgraded=false err=nil, got ok=%v upgraded=%v err=%v", ok2, upgraded2, err2)
			}
		})
	}
}

func TestVerifyArgon2idMalformedHashes(t *testing.T) {
	malformed := []string{
		"",
		"$argon2id$",
		"$argon2id$v=18$m=65536,t=3,p=2$aaaa$bbbb",
		"$argon2id$v=19$m=0,t=3,p=2$aaaa$bbbb",
		"$argon2id$v=19$m=65536,t=0,p=2$aaaa$bbbb",
		"$argon2id$v=19$m=65536,t=3,p=0$aaaa$bbbb",
		"$argon2id$v=19$m=65536,t=3,p=2$***$***",
	}
	for _, h := range malformed {
		if ok, needsUpgrade := verify_user_pass("anything", h); ok || needsUpgrade {
			t.Fatalf("malformed hash %q should fail verification", h)
		}
	}
}

func TestSignalSendsDirectSignalSecretHeader(t *testing.T) {
	origBaseURL := directSignalBaseURL
	origSecret := DIRECT_SIGNAL_SECRET
	t.Cleanup(func() {
		directSignalBaseURL = origBaseURL
		DIRECT_SIGNAL_SECRET = origSecret
	})

	var gotSecret string
	var gotPart string
	var gotMessage string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotSecret = r.Header.Get("X-Direct-Signal-Secret")
		gotPart = r.URL.Query().Get("part")
		gotMessage = r.URL.Query().Get("message")
		if gotSecret != "test-signal-secret" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	directSignalBaseURL = srv.URL
	DIRECT_SIGNAL_SECRET = "test-signal-secret"

	if res := Signal(10, 20, 30, "hello world"); res != 1 {
		t.Fatalf("expected Signal() to return 1 on 200 OK, got %d", res)
	}
	if gotSecret != "test-signal-secret" || gotPart != "10,20,30" || gotMessage != "hello world" {
		t.Fatalf("unexpected signal request: secret=%q part=%q msg=%q", gotSecret, gotPart, gotMessage)
	}

	DIRECT_SIGNAL_SECRET = "wrong-secret"
	if res := Signal(10, 20, 30, "hello"); res != 0 {
		t.Fatalf("expected Signal() to return 0 on 401 Unauthorized, got %d", res)
	}
}
