//go:build cgo

package ssh

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"net"
	"testing"
)

func TestSNTRUP761KEMRoundTrip(t *testing.T) {
	publicKey, secretKey, err := sntrup761Keypair()
	if err != nil {
		t.Fatal(err)
	}
	if len(publicKey) != sntrup761PublicKeySize || len(secretKey) != sntrup761SecretKeySize {
		t.Fatalf("unexpected key lengths: public=%d secret=%d", len(publicKey), len(secretKey))
	}
	ciphertext, encapsulatedSecret, err := sntrup761Encapsulate(publicKey)
	if err != nil {
		t.Fatal(err)
	}
	if len(ciphertext) != sntrup761CiphertextSize {
		t.Fatalf("unexpected ciphertext length: %d", len(ciphertext))
	}
	decapsulatedSecret, err := sntrup761Decapsulate(secretKey, ciphertext)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(encapsulatedSecret, decapsulatedSecret) {
		t.Fatal("encapsulation and decapsulation produced different shared secrets")
	}
}

func TestSNTRUPKEXAndUMACInMemorySSHHandshake(t *testing.T) {
	for _, kexName := range []string{KeyExchangeSNTRUP761X25519, KeyExchangeSNTRUP761X25519OpenSSH} {
		for _, macName := range []string{UMAC128, InsecureUMAC64} {
			t.Run(kexName+"/"+macName, func(t *testing.T) {
				_, privateKey, err := ed25519.GenerateKey(rand.Reader)
				if err != nil {
					t.Fatal(err)
				}
				hostKey, err := NewSignerFromKey(privateKey)
				if err != nil {
					t.Fatal(err)
				}

				serverConfig := &ServerConfig{
					Config: Config{
						KeyExchanges: []string{kexName},
						Ciphers:      []string{CipherAES128CTR},
						MACs:         []string{macName},
					},
					NoClientAuth: true,
				}
				serverConfig.AddHostKey(hostKey)
				clientConfig := &ClientConfig{
					Config: Config{
						KeyExchanges: []string{kexName},
						Ciphers:      []string{CipherAES128CTR},
						MACs:         []string{macName},
					},
					User:            "test",
					HostKeyCallback: InsecureIgnoreHostKey(),
				}

				listener, err := net.Listen("tcp", "127.0.0.1:0")
				if err != nil {
					t.Fatal(err)
				}
				defer listener.Close()
				clientSide, err := net.Dial("tcp", listener.Addr().String())
				if err != nil {
					t.Fatal(err)
				}
				serverSide, err := listener.Accept()
				if err != nil {
					clientSide.Close()
					t.Fatal(err)
				}
				serverErr := make(chan error, 1)
				go func() {
					server, _, _, err := NewServerConn(serverSide, serverConfig)
					if server != nil {
						server.Close()
					}
					serverErr <- err
				}()

				client, _, _, err := NewClientConn(clientSide, "in-memory", clientConfig)
				if err != nil {
					serverSide.Close()
					t.Fatal(err)
				}
				negotiated := client.(AlgorithmsConnMetadata).Algorithms()
				if negotiated.KeyExchange != kexName || negotiated.Read.MAC != macName || negotiated.Write.MAC != macName {
					client.Close()
					t.Fatalf("unexpected negotiated algorithms: KEX=%q read MAC=%q write MAC=%q", negotiated.KeyExchange, negotiated.Read.MAC, negotiated.Write.MAC)
				}
				client.Close()
				if err := <-serverErr; err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}
