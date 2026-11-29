package permission

// LocalNetworkNeeded reports whether the system asks the user before the app
// may reach the local network. macOS does, since macOS 15.
const LocalNetworkNeeded = true

// LocalNetworkSettingsURL opens the Local Network list in System Settings.
const LocalNetworkSettingsURL = "x-apple.systempreferences:com.apple.settings.PrivacySecurity.extension?Privacy_LocalNetwork"
