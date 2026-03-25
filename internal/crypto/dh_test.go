package crypto

import (
	"math/big"
	"testing"
)

func TestGeneratePrivateKeyIsPositive(t *testing.T) {
	priv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatalf("GeneratePrivateKey: %v", err)
	}
	if priv.Sign() <= 0 {
		t.Error("private key must be positive")
	}
}

func TestGeneratePrivateKeyLessThanP(t *testing.T) {
	priv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	if priv.Cmp(P) >= 0 {
		t.Error("private key must be < P")
	}
}

func TestGeneratePrivateKeyIsRandom(t *testing.T) {
	k1, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	k2, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	if k1.Cmp(k2) == 0 {
		t.Error("two generated private keys should not be equal (birthday collision is astronomically unlikely)")
	}
}

func TestGeneratePublicKeyIsPositive(t *testing.T) {
	priv, _ := GeneratePrivateKey()
	pub := GeneratePublicKey(priv)
	if pub.Sign() <= 0 {
		t.Error("public key must be positive")
	}
}

func TestGeneratePublicKeyLessThanP(t *testing.T) {
	priv, _ := GeneratePrivateKey()
	pub := GeneratePublicKey(priv)
	if pub.Cmp(P) >= 0 {
		t.Error("public key must be < P")
	}
}

func TestDHSharedSecretSymmetry(t *testing.T) {
	// Alice and Bob each generate key pairs
	alicePriv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	alicePub := GeneratePublicKey(alicePriv)

	bobPriv, err := GeneratePrivateKey()
	if err != nil {
		t.Fatal(err)
	}
	bobPub := GeneratePublicKey(bobPriv)

	// Compute shared secrets
	aliceShared := ComputeSharedSecret(bobPub, alicePriv)
	bobShared := ComputeSharedSecret(alicePub, bobPriv)

	if aliceShared.Cmp(bobShared) != 0 {
		t.Error("DH shared secrets must be equal: alice and bob should agree")
	}
}

func TestDHSharedSecretNotZero(t *testing.T) {
	priv, _ := GeneratePrivateKey()
	pub := GeneratePublicKey(priv)

	priv2, _ := GeneratePrivateKey()
	shared := ComputeSharedSecret(pub, priv2)

	if shared.Sign() == 0 {
		t.Error("shared secret must not be zero")
	}
}

func TestBytesAndBigIntFromBytesRoundTrip(t *testing.T) {
	original := big.NewInt(123456789)
	b := Bytes(original)
	recovered := BigIntFromBytes(b)

	if original.Cmp(recovered) != 0 {
		t.Errorf("round-trip failed: got %v, want %v", recovered, original)
	}
}

func TestBytesRoundTripWithPublicKey(t *testing.T) {
	priv, _ := GeneratePrivateKey()
	pub := GeneratePublicKey(priv)

	b := Bytes(pub)
	recovered := BigIntFromBytes(b)

	if pub.Cmp(recovered) != 0 {
		t.Error("public key bytes round-trip failed")
	}
}

func TestHexIsNonEmpty(t *testing.T) {
	priv, _ := GeneratePrivateKey()
	h := Hex(priv)
	if len(h) == 0 {
		t.Error("Hex should return non-empty string")
	}
}

func TestHexIsHexadecimal(t *testing.T) {
	n := big.NewInt(255) // 0xff
	h := Hex(n)
	if h != "ff" {
		t.Errorf("Hex(255) = %q, want \"ff\"", h)
	}
}

func TestHexZero(t *testing.T) {
	h := Hex(big.NewInt(0))
	if h != "0" {
		t.Errorf("Hex(0) = %q, want \"0\"", h)
	}
}

func TestBigIntFromBytesEmpty(t *testing.T) {
	n := BigIntFromBytes([]byte{})
	if n.Sign() != 0 {
		t.Errorf("BigIntFromBytes(empty) should be 0, got %v", n)
	}
}

func TestComputeSharedSecretConsistency(t *testing.T) {
	// Same inputs must always produce the same output
	priv, _ := GeneratePrivateKey()
	otherPub := GeneratePublicKey(priv)

	s1 := ComputeSharedSecret(otherPub, priv)
	s2 := ComputeSharedSecret(otherPub, priv)

	if s1.Cmp(s2) != 0 {
		t.Error("ComputeSharedSecret must be deterministic")
	}
}
