package sshclient

import "golang.org/x/crypto/ssh"

// OfferedAlgorithms returns implemented SSH algorithms with modern choices
// first and legacy compatibility algorithms last.
func OfferedAlgorithms() ssh.Algorithms {
	modern := ssh.SupportedAlgorithms()
	legacy := ssh.InsecureAlgorithms()
	return ssh.Algorithms{
		KeyExchanges:   appendUniqueAlgorithms(modern.KeyExchanges, legacy.KeyExchanges),
		Ciphers:        appendUniqueAlgorithms(modern.Ciphers, legacy.Ciphers),
		MACs:           appendUniqueAlgorithms(modern.MACs, legacy.MACs),
		HostKeys:       appendUniqueAlgorithms(modern.HostKeys, legacy.HostKeys),
		PublicKeyAuths: appendUniqueAlgorithms(modern.PublicKeyAuths, legacy.PublicKeyAuths),
	}
}

func appendUniqueAlgorithms(preferred, fallback []string) []string {
	result := append([]string(nil), preferred...)
	seen := make(map[string]struct{}, len(result)+len(fallback))
	for _, algorithm := range result {
		seen[algorithm] = struct{}{}
	}
	for _, algorithm := range fallback {
		if _, exists := seen[algorithm]; exists {
			continue
		}
		result = append(result, algorithm)
		seen[algorithm] = struct{}{}
	}
	return result
}
