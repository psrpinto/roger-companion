#include <dns_sd.h>
#include <stdint.h>

// Implemented in Go (search_darwin.go). ctx is a cgo.Handle.
extern void browseReply(uintptr_t ctx, DNSServiceFlags flags, uint32_t iface, DNSServiceErrorType err, char *name);
extern void resolveReply(uintptr_t ctx, DNSServiceErrorType err, char *host, uint16_t txtLen, unsigned char *txt);

DNSServiceErrorType browse(DNSServiceRef *ref, const char *type, uintptr_t ctx);
DNSServiceErrorType resolve(DNSServiceRef *ref, uint32_t iface, const char *name, const char *type, uintptr_t ctx);
