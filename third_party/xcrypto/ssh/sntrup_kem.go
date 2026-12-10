//go:build cgo

package ssh

/*
#cgo CFLAGS: -DUSE_SNTRUP761X25519
#include <stdlib.h>
int xyzShellSntrupKeypair(unsigned char *pk, unsigned char *sk);
int xyzShellSntrupEncapsulate(unsigned char *ct, unsigned char *ss, const unsigned char *pk);
int xyzShellSntrupDecapsulate(unsigned char *ss, const unsigned char *ct, const unsigned char *sk);
*/
import "C"

import (
	"crypto/rand"
	"crypto/sha512"
	"errors"
	"unsafe"
)

const (
	sntrup761PublicKeySize  = 1158
	sntrup761SecretKeySize  = 1763
	sntrup761CiphertextSize = 1039
	sntrup761SharedKeySize  = 32
)

func sntrupAvailable() bool { return true }

func sntrup761Keypair() (publicKey, secretKey []byte, err error) {
	publicKey = make([]byte, sntrup761PublicKeySize)
	secretKey = make([]byte, sntrup761SecretKeySize)
	if C.xyzShellSntrupKeypair((*C.uchar)(unsafe.Pointer(&publicKey[0])), (*C.uchar)(unsafe.Pointer(&secretKey[0]))) != 0 {
		return nil, nil, errors.New("ssh: SNTRUP761 key generation failed")
	}
	return publicKey, secretKey, nil
}

func sntrup761Encapsulate(publicKey []byte) (ciphertext, sharedKey []byte, err error) {
	if len(publicKey) != sntrup761PublicKeySize {
		return nil, nil, errors.New("ssh: invalid SNTRUP761 public key length")
	}
	ciphertext = make([]byte, sntrup761CiphertextSize)
	sharedKey = make([]byte, sntrup761SharedKeySize)
	if C.xyzShellSntrupEncapsulate(
		(*C.uchar)(unsafe.Pointer(&ciphertext[0])),
		(*C.uchar)(unsafe.Pointer(&sharedKey[0])),
		(*C.uchar)(unsafe.Pointer(&publicKey[0])),
	) != 0 {
		return nil, nil, errors.New("ssh: SNTRUP761 encapsulation failed")
	}
	return ciphertext, sharedKey, nil
}

func sntrup761Decapsulate(secretKey, ciphertext []byte) ([]byte, error) {
	if len(secretKey) != sntrup761SecretKeySize || len(ciphertext) != sntrup761CiphertextSize {
		return nil, errors.New("ssh: invalid SNTRUP761 key or ciphertext length")
	}
	sharedKey := make([]byte, sntrup761SharedKeySize)
	if C.xyzShellSntrupDecapsulate(
		(*C.uchar)(unsafe.Pointer(&sharedKey[0])),
		(*C.uchar)(unsafe.Pointer(&ciphertext[0])),
		(*C.uchar)(unsafe.Pointer(&secretKey[0])),
	) != 0 {
		return nil, errors.New("ssh: SNTRUP761 decapsulation failed")
	}
	return sharedKey, nil
}

//export xyzShellSntrupRandomBytes
func xyzShellSntrupRandomBytes(out *C.uchar, length C.ulonglong) {
	buffer := unsafe.Slice((*byte)(unsafe.Pointer(out)), int(length))
	if _, err := rand.Read(buffer); err != nil {
		panic(err)
	}
}

//export xyzShellSntrupSHA512
func xyzShellSntrupSHA512(out *C.uchar, in *C.uchar, length C.ulonglong) {
	input := unsafe.Slice((*byte)(unsafe.Pointer(in)), int(length))
	sum := sha512.Sum512(input)
	copy(unsafe.Slice((*byte)(unsafe.Pointer(out)), len(sum)), sum[:])
}
