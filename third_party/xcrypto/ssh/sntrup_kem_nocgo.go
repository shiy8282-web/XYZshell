//go:build !cgo

package ssh

import "errors"

const (
	sntrup761PublicKeySize  = 1158
	sntrup761SecretKeySize  = 1763
	sntrup761CiphertextSize = 1039
	sntrup761SharedKeySize  = 32
)

func sntrupAvailable() bool { return false }

func sntrup761Keypair() ([]byte, []byte, error) {
	return nil, nil, errors.New("ssh: SNTRUP761 is unavailable because this build has cgo disabled")
}

func sntrup761Encapsulate([]byte) ([]byte, []byte, error) {
	return nil, nil, errors.New("ssh: SNTRUP761 is unavailable because this build has cgo disabled")
}

func sntrup761Decapsulate([]byte, []byte) ([]byte, error) {
	return nil, errors.New("ssh: SNTRUP761 is unavailable because this build has cgo disabled")
}
