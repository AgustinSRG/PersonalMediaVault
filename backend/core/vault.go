// Vault main struct

package core

import (
	"path"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Vault main data struct
type Vault struct {
	Path string // Vault path

	Credentials *VaultCredentialsManager // Manages vault credentials
	Sessions    *SessionManager          // Manages active user sessions
	Invites     *InvitationManager       // Manages invite codes

	Media *MediaAssetsManager // Media assets

	Tasks *TaskManager // Manages media encoding tasks

	Index  *VaultMainIndex     // Main index with all media assets
	Tags   *VaultTagManager    // Tags (unsorted lists)
	Albums *VaultAlbumsManager // Albums (sorted lists)

	HomePage *HomePageConfigManager // Home page config

	SemanticSearch *SemanticSearchSystem // Semantic search sub-system (may be nil if disabled)

	AssetDeletionManager *AssetDeletionManager

	Config *UserConfigManager // User config
}

// Vault initialization process
// base_path - Vault path
// preview_cache_size - Max size of the preview cache
func (vault *Vault) Initialize(base_path string, preview_cache_size int) error {
	vault.Path = base_path

	vault.Credentials = &VaultCredentialsManager{}
	err := vault.Credentials.Initialize(base_path)

	if err != nil {
		return err
	}

	vault.Sessions = &SessionManager{}
	vault.Sessions.Initialize(vault)

	vault.Invites = &InvitationManager{}
	vault.Invites.Initialize(vault)

	vault.Media = &MediaAssetsManager{}
	vault.Media.Initialize(vault, preview_cache_size)

	vault.Tasks = &TaskManager{}
	err = vault.Tasks.Initialize(base_path, vault)

	if err != nil {
		return err
	}

	vault.Index = &VaultMainIndex{}
	err = vault.Index.Initialize(path.Join(base_path, "main.index"))

	if err != nil {
		return err
	}

	vault.Tags = &VaultTagManager{}
	err = vault.Tags.Initialize(base_path)

	if err != nil {
		return err
	}

	vault.Albums = &VaultAlbumsManager{}
	vault.Albums.Initialize(vault)

	vault.Config = &UserConfigManager{}
	vault.Config.Initialize(base_path)

	vault.HomePage = &HomePageConfigManager{}
	vault.HomePage.Initialize(base_path)

	vault.AssetDeletionManager = &AssetDeletionManager{}
	vault.AssetDeletionManager.Initialize(vault)

	semanticSearchConfig := LoadSemanticSearchConfig()

	if semanticSearchConfig != nil && semanticSearchConfig.Enabled {
		semanticSearchSubSystem, err := CreateSemanticSearchSystem(vault, semanticSearchConfig)

		if err == nil {
			vault.SemanticSearch = semanticSearchSubSystem
		} else {
			utils.LogErrorMsg("Semantic Search Sub-system failed to initialize: " + err.Error())
		}
	}

	return nil
}
