// Recover assets:
// - Recovers non-indexed media assets

package core

import (
	"encoding/hex"
	"fmt"
	"os"
	"path"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Recovers non-indexed media assets
// vault - Reference to the vault to handle
func RecoverVaultAssets(vault *Vault) {
	// Get the full list of media assets in the vault, and check if they exists in the main index

	index, err := vault.Index.StartWrite()

	if err != nil {
		vault.Index.CancelWrite(index)
		utils.LogError(err)
		os.Exit(1)
	}

	dirs, err := os.ReadDir(path.Join(vault.Path, "media"))

	if err == nil {
		for i := 0; i < len(dirs); i++ {
			if dirs[i].Type().IsDir() {
				media_ids := fetchMediaIds(path.Join(vault.Path, "media", dirs[i].Name()))

				for j := 0; j < len(media_ids); j++ {
					media_id := media_ids[j]

					prefixByte := byte(media_id % 256)
					prefixByteHex := hex.EncodeToString([]byte{prefixByte})

					if dirs[i].Name() != prefixByteHex {
						continue
					}

					exists, _, err := index.File.BinarySearch(media_id)

					if err != nil {
						vault.Index.CancelWrite(index)
						utils.LogError(err)
						os.Exit(1)
					}

					if !exists {
						// Remove directory
						utils.LogInfo("Found missing asset: Media folder not indexed 'media/" + dirs[i].Name() + "/" + fmt.Sprint(media_id) + "' (adding)")
						_, _, err = index.File.AddValue(media_id)

						if err != nil {
							vault.Index.CancelWrite(index)
							utils.LogError(err)
							os.Exit(1)
						}
					}
				}

			}
		}
	}

	err = vault.Index.EndWrite(index)

	if err != nil {
		utils.LogError(err)
		os.Exit(1)
	}
}
