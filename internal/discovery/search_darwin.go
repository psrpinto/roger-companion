package discovery

/*
#include <stdlib.h>
#include "dnssd_darwin.h"
*/
import "C"

import (
	"context"
	"fmt"
	"runtime/cgo"
	"time"
	"unsafe"

	"golang.org/x/sys/unix"
)

// On macOS the system's mDNS service (dns_sd) searches. Listening for mDNS
// ourselves would make the macOS firewall ask the user to allow incoming
// connections, and dns_sd also tells when local network access is refused.

// resolveTimeout is how long search waits for each device's details.
const resolveTimeout = time.Second

// Probe searches briefly, and returns ErrDenied if the system refuses the
// app local network access. On first use, it makes macOS ask the user.
func Probe(ctx context.Context) error {
	_, err := browseInstances(ctx, time.Second)
	return err
}

func search(ctx context.Context, found func(Device)) error {
	instances, err := browseInstances(ctx, timeout)
	if err != nil {
		return err
	}
	for _, inst := range instances {
		d, ok, err := resolveInstance(ctx, inst)
		if err != nil {
			return err
		}
		if ok {
			found(d)
		}
	}
	return nil
}

// instance is a service instance found by browsing.
type instance struct {
	name  string
	iface uint32
}

// browseState collects browse replies. dns_sd calls back on the goroutine
// that processes results, so it needs no lock.
type browseState struct {
	instances []instance
	seen      map[string]bool
	// batchDone is set by the last reply of a batch. mDNSResponder answers
	// from its cache at once, in one batch.
	batchDone bool
	err       error
}

// browseInstances returns the instances of Service found by the first batch
// of replies, or within timeout if none come sooner.
func browseInstances(ctx context.Context, timeout time.Duration) ([]instance, error) {
	state := &browseState{seen: map[string]bool{}}
	h := cgo.NewHandle(state)
	defer h.Delete()

	serviceType := C.CString(Service)
	defer C.free(unsafe.Pointer(serviceType))
	var ref C.DNSServiceRef
	if code := C.browse(&ref, serviceType, C.uintptr_t(h)); code != C.kDNSServiceErr_NoError {
		return nil, dnssdError(code)
	}
	defer C.DNSServiceRefDeallocate(ref)

	err := process(ctx, ref, time.Now().Add(timeout), func() bool { return state.err != nil || state.batchDone })
	if state.err != nil {
		return nil, state.err
	}
	return state.instances, err
}

//export browseReply
func browseReply(ctx C.uintptr_t, flags C.DNSServiceFlags, iface C.uint32_t, code C.DNSServiceErrorType, name *C.char) {
	state := cgo.Handle(ctx).Value().(*browseState)
	if code != C.kDNSServiceErr_NoError {
		state.err = dnssdError(code)
		return
	}
	state.batchDone = flags&C.kDNSServiceFlagsMoreComing == 0
	// A device on several interfaces is reported once per interface.
	n := C.GoString(name)
	if flags&C.kDNSServiceFlagsAdd == 0 || state.seen[n] {
		return
	}
	state.seen[n] = true
	state.instances = append(state.instances, instance{name: n, iface: uint32(iface)})
}

// resolveState collects the reply to a resolve.
type resolveState struct {
	host string
	txt  []byte
	done bool
	err  error
}

// resolveInstance returns inst's details, and false if they didn't come in
// time.
func resolveInstance(ctx context.Context, inst instance) (Device, bool, error) {
	state := &resolveState{}
	h := cgo.NewHandle(state)
	defer h.Delete()

	name := C.CString(inst.name)
	defer C.free(unsafe.Pointer(name))
	serviceType := C.CString(Service)
	defer C.free(unsafe.Pointer(serviceType))
	var ref C.DNSServiceRef
	if code := C.resolve(&ref, C.uint32_t(inst.iface), name, serviceType, C.uintptr_t(h)); code != C.kDNSServiceErr_NoError {
		return Device{}, false, dnssdError(code)
	}
	defer C.DNSServiceRefDeallocate(ref)

	err := process(ctx, ref, time.Now().Add(resolveTimeout), func() bool { return state.done || state.err != nil })
	switch {
	case state.err != nil:
		return Device{}, false, state.err
	case err != nil:
		return Device{}, false, err
	case !state.done:
		return Device{}, false, nil
	}
	return newDevice(inst.name, state.host, parseTXT(state.txt)), true, nil
}

//export resolveReply
func resolveReply(ctx C.uintptr_t, code C.DNSServiceErrorType, host *C.char, txtLen C.uint16_t, txt *C.uchar) {
	state := cgo.Handle(ctx).Value().(*resolveState)
	if code != C.kDNSServiceErr_NoError {
		state.err = dnssdError(code)
		return
	}
	state.host = C.GoString(host)
	state.txt = C.GoBytes(unsafe.Pointer(txt), C.int(txtLen))
	state.done = true
}

// process handles ref's replies until stop returns true, the deadline
// passes or ctx is done.
func process(ctx context.Context, ref C.DNSServiceRef, deadline time.Time, stop func() bool) error {
	fds := []unix.PollFd{{Fd: int32(C.DNSServiceRefSockFD(ref)), Events: unix.POLLIN}}
	for !stop() {
		if err := ctx.Err(); err != nil {
			return err
		}
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return nil
		}
		// Wake up regularly to notice ctx.
		wait := min(remaining, 100*time.Millisecond)
		n, err := unix.Poll(fds, int(wait.Milliseconds())+1)
		if err == unix.EINTR {
			continue
		}
		if err != nil {
			return err
		}
		if n > 0 {
			if code := C.DNSServiceProcessResult(ref); code != C.kDNSServiceErr_NoError {
				return dnssdError(code)
			}
		}
	}
	return nil
}

func dnssdError(code C.DNSServiceErrorType) error {
	if code == C.kDNSServiceErr_PolicyDenied {
		return ErrDenied
	}
	return fmt.Errorf("mDNS service error %d", int(code))
}
