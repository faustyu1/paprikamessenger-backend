package crypto

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// Simple Diffie-Hellman implementation for Prototype
// uses a fixed prime P and generator G for simplicity
// In production, these should be securely negotiated or standard constant groups (RFC 3526)

var (
	// P is a 2048-bit prime (simplified here to a small prime for prototype readability, 
    // in real code use big.Int.SetString with a real 2048-bit prime hex)
	P, _ = new(big.Int).SetString("FFFFFFFFFFFFFFFFC90FDAA22168C234C4C6628B80DC1CD129024E088A67CC74020BBEA63B139B22514A08798E3404DDEF9519B3CD3A431B302B0A6DF25F14374FE1356D6D51C245E485B576625E7EC6F44C42E9A637ED6B0BFF5CB6F406B7EDEE386BFB5A899FA5AE9F24117C4B1FE649286651ECE45B3DC2007CB8A163BF0598DA48361C55D39A69163FA8FD24CF5F83655D23DCA3AD961C62F356208552BB9ED529077096966D670C354E4ABC9804F1746C08CA18217C32905E462E36CE3BE39E772C180E86039B2783A2EC07A28FB5C55DF06F4C52C9DE2BCBF6955817183995497CEA956AE515D2261898FA051015728E5A8AACAA68FFFFFFFFFFFFFFFF", 16)
	G    = big.NewInt(2)
)

// GeneratePrivateKey generates a random private key
func GeneratePrivateKey() (*big.Int, error) {
	return rand.Int(rand.Reader, P)
}

// GeneratePublicKey calculates G^Private % P
func GeneratePublicKey(privateKey *big.Int) *big.Int {
	return new(big.Int).Exp(G, privateKey, P)
}

// ComputeSharedSecret calculates PublicOther^Private % P
func ComputeSharedSecret(otherPublicKey, privateKey *big.Int) *big.Int {
	return new(big.Int).Exp(otherPublicKey, privateKey, P)
}

// Bytes returns the byte representation of the big int
func Bytes(n *big.Int) []byte {
	return n.Bytes()
}

// BigIntFromBytes converts bytes to big int
func BigIntFromBytes(b []byte) *big.Int {
	return new(big.Int).SetBytes(b)
}

// Hex returns hex string
func Hex(n *big.Int) string {
	return fmt.Sprintf("%x", n)
}
