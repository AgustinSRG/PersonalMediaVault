// Global vault

package core

var (
	globalVault *Vault = nil
)

// Gets the global instance of the vault
func GetVault() *Vault {
	return globalVault
}

// Sets the global instance
// Warning: No thread safety. Call once at startup
func SetVault(vault *Vault) {
	globalVault = vault
}
