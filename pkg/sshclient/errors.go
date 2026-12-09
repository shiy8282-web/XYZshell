package sshclient

import (
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/ssh"
)

// ErrorSummary returns a short status-bar message for an SSH connection error.
func ErrorSummary(err error) string {
	var negotiationErr *ssh.AlgorithmNegotiationError
	if errors.As(err, &negotiationErr) {
		return "SSH 算法不兼容：" + algorithmCategory(negotiationErr.What)
	}
	return "SSH 连接失败，详情见提示"
}

func describeConnectError(err error) error {
	var negotiationErr *ssh.AlgorithmNegotiationError
	if errors.As(err, &negotiationErr) {
		return &algorithmNegotiationFailure{cause: negotiationErr}
	}
	return fmt.Errorf("SSH 握手或身份验证失败：%w", err)
}

type algorithmNegotiationFailure struct {
	cause *ssh.AlgorithmNegotiationError
}

func (e *algorithmNegotiationFailure) Error() string {
	return fmt.Sprintf("SSH 算法协商失败：%s没有共同算法\n本程序：%s\n设备：%s",
		algorithmCategory(e.cause.What),
		formatAlgorithmList(e.cause.SupportedAlgorithms),
		formatAlgorithmList(e.cause.RequestedAlgorithms))
}

func (e *algorithmNegotiationFailure) Unwrap() error { return e.cause }

func algorithmCategory(what string) string {
	switch what {
	case "key exchange":
		return "密钥交换（KEX）"
	case "host key":
		return "主机密钥"
	case "client to server cipher":
		return "客户端到设备的加密算法"
	case "server to client cipher":
		return "设备到客户端的加密算法"
	case "client to server MAC":
		return "客户端到设备的 MAC 校验算法"
	case "server to client MAC":
		return "设备到客户端的 MAC 校验算法"
	case "client to server compression":
		return "客户端到设备的压缩算法"
	case "server to client compression":
		return "设备到客户端的压缩算法"
	case "public key signature algorithm":
		return "公钥签名算法"
	default:
		return what
	}
}

func formatAlgorithmList(algorithms []string) string {
	if len(algorithms) <= 7 {
		return strings.Join(algorithms, ", ")
	}
	parts := append([]string(nil), algorithms[:3]...)
	parts = append(parts, "…")
	parts = append(parts, algorithms[len(algorithms)-3:]...)
	return fmt.Sprintf("%s（共 %d 项）", strings.Join(parts, ", "), len(algorithms))
}
