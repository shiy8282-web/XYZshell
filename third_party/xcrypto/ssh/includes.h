#ifndef XYZ_SSH_SNTRUP_INCLUDES_H
#define XYZ_SSH_SNTRUP_INCLUDES_H

#include <stddef.h>
#include <stdint.h>
#include <string.h>

static inline void xyz_sntrup_bzero(void *ptr, size_t len) {
	volatile unsigned char *p = (volatile unsigned char *)ptr;
	while (len-- > 0)
		*p++ = 0;
}
#define explicit_bzero xyz_sntrup_bzero

#endif
