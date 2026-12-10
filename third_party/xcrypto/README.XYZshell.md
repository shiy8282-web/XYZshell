# Local SSH compatibility fork

This directory contains the runtime packages from `golang.org/x/crypto` v0.57.0 needed by XYZshell.

XYZshell carries this local fork to add legacy HMAC-RIPEMD160 SSH MAC names, the 8192-bit DH group18 key exchange, and AES-192/256-CBC compatibility ciphers for network devices. Standard modern algorithms remain first in the client preference list; legacy ciphers and MACs are offered afterward as compatibility fallbacks. SNTRUP hybrid key exchange and UMAC MAC algorithms are not implemented in this fork.

The upstream Go Authors license is included in `LICENSE`.
