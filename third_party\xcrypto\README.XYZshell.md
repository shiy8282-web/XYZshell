# Local SSH compatibility fork

This directory contains the runtime packages from `golang.org/x/crypto` v0.57.0 needed by XYZshell.

XYZshell carries this narrow local fork to add legacy HMAC-RIPEMD160 SSH MAC names required by some network devices. Standard modern MACs remain first in the client preference list; the RIPEMD160 variants are offered afterward as compatibility fallbacks. The fork also exposes the upstream Diffie-Hellman group-exchange SHA-256 implementation through the client's configured algorithm list.

The upstream Go Authors license is included in `LICENSE`.
