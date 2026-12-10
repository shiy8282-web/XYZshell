package ssh

import (
	"crypto"
	"crypto/sha512"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/curve25519"
)

// sntrup761X25519SHA512 implements the hybrid SSH key exchange from RFC 9941.
type sntrup761X25519SHA512 struct{}

func (kex *sntrup761X25519SHA512) Client(c packetConn, rand io.Reader, magics *handshakeMagics) (*kexResult, error) {
	publicKey, secretKey, err := sntrup761Keypair()
	if err != nil {
		return nil, err
	}
	defer clear(secretKey)

	var x25519kp curve25519KeyPair
	if err := x25519kp.generate(rand); err != nil {
		return nil, err
	}
	defer clear(x25519kp.priv[:])
	clientPublic := make([]byte, 0, sntrup761PublicKeySize+32)
	clientPublic = append(clientPublic, publicKey...)
	clientPublic = append(clientPublic, x25519kp.pub[:]...)
	if err := c.writePacket(Marshal(&kexECDHInitMsg{ClientPubKey: clientPublic})); err != nil {
		return nil, err
	}

	packet, err := c.readPacket()
	if err != nil {
		return nil, err
	}
	var reply kexECDHReplyMsg
	if err := Unmarshal(packet, &reply); err != nil {
		return nil, err
	}
	if len(reply.EphemeralPubKey) != sntrup761CiphertextSize+32 {
		return nil, errors.New("ssh: peer's SNTRUP761/X25519 public value has wrong length")
	}

	sntrupSecret, err := sntrup761Decapsulate(secretKey, reply.EphemeralPubKey[:sntrup761CiphertextSize])
	if err != nil {
		return nil, err
	}
	defer clear(sntrupSecret)
	x25519Secret, err := curve25519.X25519(x25519kp.priv[:], reply.EphemeralPubKey[sntrup761CiphertextSize:])
	if err != nil {
		return nil, fmt.Errorf("ssh: peer's SNTRUP761/X25519 public value is not valid: %w", err)
	}
	defer clear(x25519Secret)
	sharedSecret := sha512.Sum512(append(sntrupSecret, x25519Secret...))
	defer clear(sharedSecret[:])
	K := make([]byte, stringLength(len(sharedSecret)))
	marshalString(K, sharedSecret[:])

	h := crypto.SHA512.New()
	magics.write(h)
	writeString(h, reply.HostKey)
	writeString(h, clientPublic)
	writeString(h, reply.EphemeralPubKey)
	h.Write(K)

	return &kexResult{
		H:         h.Sum(nil),
		K:         K,
		HostKey:   reply.HostKey,
		Signature: reply.Signature,
		Hash:      crypto.SHA512,
	}, nil
}

func (kex *sntrup761X25519SHA512) Server(c packetConn, rand io.Reader, magics *handshakeMagics, priv AlgorithmSigner, algo string) (*kexResult, error) {
	packet, err := c.readPacket()
	if err != nil {
		return nil, err
	}
	var init kexECDHInitMsg
	if err := Unmarshal(packet, &init); err != nil {
		return nil, err
	}
	if len(init.ClientPubKey) != sntrup761PublicKeySize+32 {
		return nil, errors.New("ssh: peer's SNTRUP761/X25519 public value has wrong length")
	}

	ciphertext, sntrupSecret, err := sntrup761Encapsulate(init.ClientPubKey[:sntrup761PublicKeySize])
	if err != nil {
		return nil, err
	}
	defer clear(sntrupSecret)

	var x25519kp curve25519KeyPair
	if err := x25519kp.generate(rand); err != nil {
		return nil, err
	}
	defer clear(x25519kp.priv[:])
	x25519Secret, err := curve25519.X25519(x25519kp.priv[:], init.ClientPubKey[sntrup761PublicKeySize:])
	if err != nil {
		return nil, fmt.Errorf("ssh: peer's SNTRUP761/X25519 public value is not valid: %w", err)
	}
	defer clear(x25519Secret)
	serverPublic := make([]byte, 0, sntrup761CiphertextSize+32)
	serverPublic = append(serverPublic, ciphertext...)
	serverPublic = append(serverPublic, x25519kp.pub[:]...)
	sharedSecret := sha512.Sum512(append(sntrupSecret, x25519Secret...))
	defer clear(sharedSecret[:])
	K := make([]byte, stringLength(len(sharedSecret)))
	marshalString(K, sharedSecret[:])

	hostKey := priv.PublicKey().Marshal()
	h := crypto.SHA512.New()
	magics.write(h)
	writeString(h, hostKey)
	writeString(h, init.ClientPubKey)
	writeString(h, serverPublic)
	h.Write(K)
	H := h.Sum(nil)

	sig, err := signAndMarshal(priv, rand, H, algo)
	if err != nil {
		return nil, err
	}
	reply := kexECDHReplyMsg{EphemeralPubKey: serverPublic, HostKey: hostKey, Signature: sig}
	if err := c.writePacket(Marshal(&reply)); err != nil {
		return nil, err
	}
	return &kexResult{H: H, K: K, HostKey: hostKey, Signature: sig, Hash: crypto.SHA512}, nil
}
