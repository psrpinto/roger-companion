// Calls into dns_sd, the system's mDNS service, passing its replies to Go.
#include "dnssd_darwin.h"

static void onBrowse(DNSServiceRef ref, DNSServiceFlags flags, uint32_t iface, DNSServiceErrorType err,
                     const char *name, const char *type, const char *domain, void *ctx) {
    browseReply((uintptr_t)ctx, flags, iface, err, (char *)name);
}

static void onResolve(DNSServiceRef ref, DNSServiceFlags flags, uint32_t iface, DNSServiceErrorType err,
                      const char *fullname, const char *host, uint16_t port, uint16_t txtLen,
                      const unsigned char *txt, void *ctx) {
    resolveReply((uintptr_t)ctx, err, (char *)host, txtLen, (unsigned char *)txt);
}

DNSServiceErrorType browse(DNSServiceRef *ref, const char *type, uintptr_t ctx) {
    return DNSServiceBrowse(ref, 0, 0, type, "local.", onBrowse, (void *)ctx);
}

DNSServiceErrorType resolve(DNSServiceRef *ref, uint32_t iface, const char *name, const char *type, uintptr_t ctx) {
    return DNSServiceResolve(ref, 0, iface, name, type, "local.", onResolve, (void *)ctx);
}
