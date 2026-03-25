package handlers

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"testing"

	"paprika-backend/internal/database"
	"paprika-backend/internal/models"
	"paprika-backend/internal/testutil"

	"github.com/labstack/echo/v4"
)

// createUserWithECDSA creates a user whose PublicKey is a real ECDSA P-256 key (PKIX/DER, base64).
// Returns the user, JWT token (for auth header), and private key.
func createUserWithECDSA(t *testing.T, username string) (models.User, string, *ecdsa.PrivateKey) {
	t.Helper()
	priv, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatalf("generate ECDSA key: %v", err)
	}
	pubDER, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		t.Fatalf("marshal public key: %v", err)
	}
	pubB64 := base64.StdEncoding.EncodeToString(pubDER)

	user, token := testutil.CreateUser(t, testDB, username, "Password1!")
	if err := database.DB.Model(&user).Update("public_key", pubB64).Error; err != nil {
		t.Fatalf("update public_key: %v", err)
	}
	user.PublicKey = pubB64
	return user, token, priv
}

// signChallenge signs challengeHex using SHA256withECDSA (DER-encoded, matches Android Keystore).
func signChallenge(t *testing.T, priv *ecdsa.PrivateKey, challengeHex string) string {
	t.Helper()
	challengeBytes, _ := hex.DecodeString(challengeHex)
	hash := sha256.Sum256(challengeBytes)
	sig, err := ecdsa.SignASN1(rand.Reader, priv, hash[:])
	if err != nil {
		t.Fatalf("sign challenge: %v", err)
	}
	return base64.StdEncoding.EncodeToString(sig)
}

// ---- CreateChallenge ----

func TestCreateChallenge_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	testutil.CreateUser(t, testDB, "chaluser1", "Password1!")

	e := echo.New()
	body := map[string]string{"username": "chaluser1"}
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/challenge", body, "")
	c := e.NewContext(req, rec)

	CreateChallenge(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["challenge_id"] == "" {
		t.Error("expected challenge_id in response")
	}
	if len(resp["challenge"]) != 64 { // 32 bytes hex
		t.Errorf("expected 64-char hex challenge, got %d chars", len(resp["challenge"]))
	}
}

func TestCreateChallenge_UserNotFound(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	body := map[string]string{"username": "nobody"}
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/challenge", body, "")
	c := e.NewContext(req, rec)

	CreateChallenge(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestCreateChallenge_MissingUsername(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/challenge", map[string]string{}, "")
	c := e.NewContext(req, rec)

	CreateChallenge(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

// ---- VerifyChallenge ----

func TestVerifyChallenge_Success(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _, priv := createUserWithECDSA(t, "verifyuser1")

	// Step 1: get challenge
	var challengeID, challengeHex string
	{
		e := echo.New()
		body := map[string]string{"username": user.Username}
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/challenge", body, "")
		c := e.NewContext(req, rec)
		CreateChallenge(c)
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		challengeID = resp["challenge_id"]
		challengeHex = resp["challenge"]
	}

	// Step 2: sign challenge
	sigB64 := signChallenge(t, priv, challengeHex)

	// Step 3: verify
	e := echo.New()
	body := map[string]string{"challenge_id": challengeID, "signature": sigB64}
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/verify", body, "")
	c := e.NewContext(req, rec)

	VerifyChallenge(c)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp map[string]string
	json.NewDecoder(rec.Body).Decode(&resp)
	if resp["token"] == "" {
		t.Error("expected JWT token in response")
	}
}

func TestVerifyChallenge_WrongSignature(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _, _ := createUserWithECDSA(t, "verifyuser2")

	// Get challenge
	var challengeID string
	{
		e := echo.New()
		body := map[string]string{"username": user.Username}
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/challenge", body, "")
		c := e.NewContext(req, rec)
		CreateChallenge(c)
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		challengeID = resp["challenge_id"]
	}

	// Sign with a DIFFERENT key
	wrongPriv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	hash := sha256.Sum256([]byte("anything"))
	wrongSig, _ := ecdsa.SignASN1(rand.Reader, wrongPriv, hash[:])
	wrongSigB64 := base64.StdEncoding.EncodeToString(wrongSig)

	e := echo.New()
	body := map[string]string{"challenge_id": challengeID, "signature": wrongSigB64}
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/verify", body, "")
	c := e.NewContext(req, rec)

	VerifyChallenge(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 for wrong signature, got %d", rec.Code)
	}
}

func TestVerifyChallenge_Idempotent(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	user, _, priv := createUserWithECDSA(t, "verifyuser3")

	var challengeID, challengeHex string
	{
		e := echo.New()
		body := map[string]string{"username": user.Username}
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/challenge", body, "")
		c := e.NewContext(req, rec)
		CreateChallenge(c)
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		challengeID = resp["challenge_id"]
		challengeHex = resp["challenge"]
	}

	sigB64 := signChallenge(t, priv, challengeHex)

	verify := func() int {
		e := echo.New()
		body := map[string]string{"challenge_id": challengeID, "signature": sigB64}
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/verify", body, "")
		c := e.NewContext(req, rec)
		VerifyChallenge(c)
		return rec.Code
	}

	if code := verify(); code != http.StatusOK {
		t.Fatalf("first verify: expected 200, got %d", code)
	}
	// Second use of same challenge must fail
	if code := verify(); code != http.StatusUnauthorized {
		t.Errorf("second verify: expected 401 (challenge already used), got %d", code)
	}
}

// ---- QR Login ----

func TestQRSession_FullFlow(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	// Device A: authorized user with ECDSA key
	user, token, priv := createUserWithECDSA(t, "qruser1")
	_ = user

	// Device B: creates QR session
	var qrID, challengeHex string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/qr/create", nil, "")
		c := e.NewContext(req, rec)
		CreateQRSession(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("create QR: expected 200, got %d", rec.Code)
		}
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		qrID = resp["qr_id"]
		challengeHex = resp["challenge"]
	}

	// Device B: polls status — should be "pending"
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodGet, "/auth/qr/status/"+qrID, nil, "")
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(qrID)
		PollQRSession(c)
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		if resp["status"] != "pending" {
			t.Errorf("expected pending, got %s", resp["status"])
		}
	}

	// Device A: signs challenge and confirms
	{
		sigB64 := signChallenge(t, priv, challengeHex)

		e := echo.New()
		body := map[string]string{"qr_id": qrID, "signature": sigB64}
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/qr/confirm", body, token)
		c := e.NewContext(req, rec)
		ConfirmQRSession(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("confirm QR: expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	}

	// Device B: polls status — should be "confirmed" with token
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodGet, "/auth/qr/status/"+qrID, nil, "")
		c := e.NewContext(req, rec)
		c.SetParamNames("id")
		c.SetParamValues(qrID)
		PollQRSession(c)
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		if resp["status"] != "confirmed" {
			t.Errorf("expected confirmed, got %s", resp["status"])
		}
		if resp["token"] == "" {
			t.Error("expected JWT token after QR confirmation")
		}
	}
}

func TestQRSession_WrongSignature(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token, _ := createUserWithECDSA(t, "qruser2")

	// Create QR session
	var qrID string
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/qr/create", nil, "")
		c := e.NewContext(req, rec)
		CreateQRSession(c)
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		qrID = resp["qr_id"]
	}

	// Sign with wrong key
	wrongPriv, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	wrongHash := sha256.Sum256([]byte("wrong"))
	wrongSig, _ := ecdsa.SignASN1(rand.Reader, wrongPriv, wrongHash[:])
	wrongSigB64 := base64.StdEncoding.EncodeToString(wrongSig)

	e := echo.New()
	body := map[string]string{"qr_id": qrID, "signature": wrongSigB64}
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/qr/confirm", body, token)
	c := e.NewContext(req, rec)
	ConfirmQRSession(c)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for wrong signature, got %d", rec.Code)
	}
}

func TestPollQRSession_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/auth/qr/status/nonexistent", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("id")
	c.SetParamValues("nonexistent-uuid")
	PollQRSession(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

// ---- Key Backup ----

func TestKeyBackup_SaveAndRestore(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	_, token := testutil.CreateUser(t, testDB, "backupuser1", "Password1!")

	// Save encrypted backup (simulating client-side AES-GCM encryption)
	fakeEncryptedBlob := base64.StdEncoding.EncodeToString([]byte("encrypted_private_key_blob"))
	fakeSalt := base64.StdEncoding.EncodeToString([]byte("random_pbkdf2_salt"))

	{
		e := echo.New()
		body := map[string]string{
			"encrypted_backup": fakeEncryptedBlob,
			"salt":             fakeSalt,
		}
		req, rec := testutil.NewRequest(http.MethodPost, "/auth/backup", body, token)
		c := e.NewContext(req, rec)
		SaveKeyBackup(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("save backup: expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
	}

	// Fetch backup (simulating new device)
	{
		e := echo.New()
		req, rec := testutil.NewRequest(http.MethodGet, "/auth/backup/backupuser1", nil, "")
		c := e.NewContext(req, rec)
		c.SetParamNames("username")
		c.SetParamValues("backupuser1")
		GetKeyBackup(c)
		if rec.Code != http.StatusOK {
			t.Fatalf("get backup: expected 200, got %d: %s", rec.Code, rec.Body.String())
		}
		var resp map[string]string
		json.NewDecoder(rec.Body).Decode(&resp)
		if resp["encrypted_backup"] != fakeEncryptedBlob {
			t.Errorf("encrypted_backup mismatch: got %q", resp["encrypted_backup"])
		}
		if resp["salt"] != fakeSalt {
			t.Errorf("salt mismatch: got %q", resp["salt"])
		}
	}
}

func TestKeyBackup_NotFound(t *testing.T) {
	requireDB(t)
	clean(t)
	testutil.InitAuth()

	// User exists but has no backup
	testutil.CreateUser(t, testDB, "nobackupuser", "Password1!")

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/auth/backup/nobackupuser", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("username")
	c.SetParamValues("nobackupuser")
	GetKeyBackup(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestKeyBackup_UserNotFound(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	req, rec := testutil.NewRequest(http.MethodGet, "/auth/backup/ghostuser999", nil, "")
	c := e.NewContext(req, rec)
	c.SetParamNames("username")
	c.SetParamValues("ghostuser999")
	GetKeyBackup(c)

	if rec.Code != http.StatusNotFound {
		t.Errorf("expected 404, got %d", rec.Code)
	}
}

func TestKeyBackup_RequiresAuth(t *testing.T) {
	requireDB(t)
	clean(t)

	e := echo.New()
	body := map[string]string{"encrypted_backup": "blob", "salt": "salt"}
	req, rec := testutil.NewRequest(http.MethodPost, "/auth/backup", body, "")
	c := e.NewContext(req, rec)
	SaveKeyBackup(c)

	if rec.Code != http.StatusUnauthorized {
		t.Errorf("expected 401 without auth, got %d", rec.Code)
	}
}
