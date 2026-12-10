#ifndef XYZ_SSH_SNTRUP_CRYPTO_API_H
#define XYZ_SSH_SNTRUP_CRYPTO_API_H

#include <stdint.h>

typedef int8_t crypto_int8;
typedef uint8_t crypto_uint8;
typedef int16_t crypto_int16;
typedef uint16_t crypto_uint16;
typedef int32_t crypto_int32;
typedef uint32_t crypto_uint32;
typedef int64_t crypto_int64;
typedef uint64_t crypto_uint64;

#define crypto_kem_sntrup761_PUBLICKEYBYTES 1158
#define crypto_kem_sntrup761_SECRETKEYBYTES 1763
#define crypto_kem_sntrup761_CIPHERTEXTBYTES 1039
#define crypto_kem_sntrup761_BYTES 32

void randombytes(void *out, unsigned long long len);
void crypto_hash_sha512(unsigned char *out, const unsigned char *in, unsigned long long len);

int crypto_kem_sntrup761_keypair(unsigned char *pk, unsigned char *sk);
int crypto_kem_sntrup761_enc(unsigned char *ct, unsigned char *ss, const unsigned char *pk);
int crypto_kem_sntrup761_dec(unsigned char *ss, const unsigned char *ct, const unsigned char *sk);

#endif
