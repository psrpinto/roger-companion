//go:build !darwin

package permission

import "context"

// LocalNetworkNeeded reports whether the system asks the user before the app
// may reach the local network. Only macOS does.
const LocalNetworkNeeded = false

// LocalNetworkSettingsURL opens the system's local network permissions. There
// are none on this system.
const LocalNetworkSettingsURL = ""

// CheckLocalNetwork reports whether the app may reach the local network: it
// always may on this system.
func CheckLocalNetwork(context.Context) (bool, error) {
	return true, nil
}
