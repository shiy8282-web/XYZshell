#include "crypto_api.h"

extern void xyzShellSntrupRandomBytes(unsigned char *out, unsigned long long len);
extern void xyzShellSntrupSHA512(unsigned char *out, const unsigned char *in, unsigned long long len);

volatile crypto_int16 crypto_int16_optblocker = 0;
volatile crypto_int32 crypto_int32_optblocker = 0;
volatile crypto_int64 crypto_int64_optblocker = 0;

void randombytes(void *out, unsigned long long len) {
	xyzShellSntrupRandomBytes((unsigned char *)out, len);
}

void crypto_hash_sha512(unsigned char *out, const unsigned char *in, unsigned long long len) {
	xyzShellSntrupSHA512(out, in, len);
}

int xyzShellSntrupKeypair(unsigned char *pk, unsigned char *sk) {
	return crypto_kem_sntrup761_keypair(pk, sk);
}

int xyzShellSntrupEncapsulate(unsigned char *ct, unsigned char *ss, const unsigned char *pk) {
	return crypto_kem_sntrup761_enc(ct, ss, pk);
}

int xyzShellSntrupDecapsulate(unsigned char *ss, const unsigned char *ct, const unsigned char *sk) {
	return crypto_kem_sntrup761_dec(ss, ct, sk);
}
