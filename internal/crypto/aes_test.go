package crypto

import (
	"bytes"
	"testing"
)

func key(size int) []byte {
	k := make([]byte, size)
	for i := range k {
		k[i] = byte(i + 1)
	}
	return k
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	plaintext := []byte("hello, paprika!")
	k := key(32)

	ciphertext, err := EncryptAESGCM(k, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM: %v", err)
	}

	got, err := DecryptAESGCM(k, ciphertext)
	if err != nil {
		t.Fatalf("DecryptAESGCM: %v", err)
	}

	if !bytes.Equal(got, plaintext) {
		t.Errorf("got %q, want %q", got, plaintext)
	}
}

func TestEncryptProducesRandomCiphertext(t *testing.T) {
	plaintext := []byte("same message")
	k := key(32)

	ct1, err := EncryptAESGCM(k, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	ct2, err := EncryptAESGCM(k, plaintext)
	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(ct1, ct2) {
		t.Error("two encryptions of the same plaintext produced identical ciphertext (nonce reuse)")
	}
}

func TestEncryptEmptyPlaintext(t *testing.T) {
	k := key(32)
	ct, err := EncryptAESGCM(k, []byte{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got, err := DecryptAESGCM(k, ct)
	if err != nil {
		t.Fatalf("DecryptAESGCM on empty plaintext: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("expected empty plaintext, got %v", got)
	}
}

func TestDecryptWrongKeyFails(t *testing.T) {
	k1 := key(32)
	k2 := make([]byte, 32)
	copy(k2, k1)
	k2[0] ^= 0xFF

	ct, err := EncryptAESGCM(k1, []byte("secret"))
	if err != nil {
		t.Fatal(err)
	}

	_, err = DecryptAESGCM(k2, ct)
	if err == nil {
		t.Error("expected error when decrypting with wrong key")
	}
}

func TestDecryptTamperedCiphertextFails(t *testing.T) {
	k := key(32)
	ct, err := EncryptAESGCM(k, []byte("important data"))
	if err != nil {
		t.Fatal(err)
	}

	// Flip last byte (auth tag area)
	ct[len(ct)-1] ^= 0xFF

	_, err = DecryptAESGCM(k, ct)
	if err == nil {
		t.Error("expected error on tampered ciphertext")
	}
}

func TestDecryptTooShortCiphertextFails(t *testing.T) {
	k := key(32)
	_, err := DecryptAESGCM(k, []byte{0x01, 0x02})
	if err == nil {
		t.Error("expected error for ciphertext shorter than nonce size")
	}
}

func TestEncryptInvalidKeyLength(t *testing.T) {
	_, err := EncryptAESGCM([]byte("short"), []byte("data"))
	if err == nil {
		t.Error("expected error for invalid AES key length")
	}
}

func TestDecryptInvalidKeyLength(t *testing.T) {
	_, err := DecryptAESGCM([]byte("short"), []byte("some ciphertext data here"))
	if err == nil {
		t.Error("expected error for invalid AES key length")
	}
}

func TestEncryptDecryptLargePayload(t *testing.T) {
	k := key(32)
	plaintext := bytes.Repeat([]byte("a"), 1024*1024) // 1 MB

	ct, err := EncryptAESGCM(k, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM large payload: %v", err)
	}

	got, err := DecryptAESGCM(k, ct)
	if err != nil {
		t.Fatalf("DecryptAESGCM large payload: %v", err)
	}

	if !bytes.Equal(got, plaintext) {
		t.Error("large payload round-trip failed")
	}
}

func TestEncryptDecrypt128BitKey(t *testing.T) {
	k := key(16) // AES-128
	plaintext := []byte("16-byte key test")

	ct, err := EncryptAESGCM(k, plaintext)
	if err != nil {
		t.Fatalf("EncryptAESGCM 128-bit: %v", err)
	}

	got, err := DecryptAESGCM(k, ct)
	if err != nil {
		t.Fatalf("DecryptAESGCM 128-bit: %v", err)
	}

	if !bytes.Equal(got, plaintext) {
		t.Errorf("128-bit key round-trip failed: got %q", got)
	}
}
