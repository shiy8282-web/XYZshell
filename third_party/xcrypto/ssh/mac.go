// Copyright 2012 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ssh

// Message authentication support

import (
	"crypto/fips140"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha512"
	"encoding/binary"
	"hash"
	"slices"

	"github.com/fakeboboliu/umac"
	"golang.org/x/crypto/ripemd160"
)

type macMode struct {
	keySize int
	etm     bool
	new     func(key []byte) hash.Hash
}

// truncatingMAC wraps around a hash.Hash and truncates the output digest to
// a given size.
type truncatingMAC struct {
	length int
	hmac   hash.Hash
}

// umacMAC adapts UMAC's nonce-taking Sum method to hash.Hash and supplies
// SSH's packet sequence number as the 64-bit UMAC nonce.
type umacMAC struct {
	hash.Hash
	nonce [8]byte
}

func (u *umacMAC) SetSequenceNumber(seq uint32) {
	binary.BigEndian.PutUint64(u.nonce[:], uint64(seq))
}

func (u *umacMAC) Sum(in []byte) []byte {
	var nonce [8]byte
	copy(nonce[:], u.nonce[:])
	return append(in, u.Hash.Sum(nonce[:])...)
}

func writeMACSequence(mac hash.Hash, seqNum uint32, seqNumBytes []byte) {
	if withSequence, ok := mac.(interface{ SetSequenceNumber(uint32) }); ok {
		withSequence.SetSequenceNumber(seqNum)
		return
	}
	binary.BigEndian.PutUint32(seqNumBytes, seqNum)
	_, _ = mac.Write(seqNumBytes)
}

func (t truncatingMAC) Write(data []byte) (int, error) {
	return t.hmac.Write(data)
}

func (t truncatingMAC) Sum(in []byte) []byte {
	out := t.hmac.Sum(in)
	return out[:len(in)+t.length]
}

func (t truncatingMAC) Reset() {
	t.hmac.Reset()
}

func (t truncatingMAC) Size() int {
	return t.length
}

func (t truncatingMAC) BlockSize() int { return t.hmac.BlockSize() }

// macModes defines the supported MACs. MACs not included are not supported
// and will not be negotiated, even if explicitly configured. When FIPS mode is
// enabled, only FIPS-approved algorithms are included.
var macModes = map[string]*macMode{}

func init() {
	macModes[HMACSHA512ETM] = &macMode{64, true, func(key []byte) hash.Hash {
		return hmac.New(sha512.New, key)
	}}
	macModes[HMACSHA256ETM] = &macMode{32, true, func(key []byte) hash.Hash {
		return hmac.New(sha256.New, key)
	}}
	macModes[HMACSHA512] = &macMode{64, false, func(key []byte) hash.Hash {
		return hmac.New(sha512.New, key)
	}}
	macModes[HMACSHA256] = &macMode{32, false, func(key []byte) hash.Hash {
		return hmac.New(sha256.New, key)
	}}
	if !fips140.Enabled() {
		supportedMACs = slices.Insert(supportedMACs, 4, UMAC128)
		macModes[UMAC128] = &macMode{16, false, func(key []byte) hash.Hash {
			return &umacMAC{Hash: umac.New16(key)}
		}}
	}

	if fips140.Enabled() {
		defaultMACs = slices.DeleteFunc(defaultMACs, func(algo string) bool {
			_, ok := macModes[algo]
			return !ok
		})
		return
	}

	macModes[HMACSHA1] = &macMode{20, false, func(key []byte) hash.Hash {
		return hmac.New(sha1.New, key)
	}}
	macModes[InsecureUMAC64] = &macMode{16, false, func(key []byte) hash.Hash {
		return &umacMAC{Hash: umac.New8(key)}
	}}
	macModes[InsecureHMACSHA196] = &macMode{20, false, func(key []byte) hash.Hash {
		return truncatingMAC{12, hmac.New(sha1.New, key)}
	}}
	newRIPEMD160MAC := func(key []byte) hash.Hash {
		return hmac.New(ripemd160.New, key)
	}
	for _, name := range []string{
		InsecureHMACRIPEMD160,
		InsecureHMACRIPEMD160OpenSSH,
		InsecureHMACRIPEMD160OpenSSHAlias,
	} {
		macModes[name] = &macMode{20, false, newRIPEMD160MAC}
	}
}
