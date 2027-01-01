// User configuration

package main

import (
	"encoding/json"
	"errors"
	"os"
	"path"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	encrypted_storage "github.com/AgustinSRG/encrypted-storage"
)

// Video resolution config
type UserConfigResolution struct {
	Width  int32 `json:"width"`  // Width (PX)
	Height int32 `json:"height"` // Height (PX)
	Fps    int32 `json:"fps"`    // Frames per second
}

// Check if resolution is the same or smaller than the original resolution
// width - Original width
// height - Original height
// fps - Original frames per second
func (res *UserConfigResolution) Fits(width int32, height int32, fps int32) bool {
	return (res.Width < width) && (res.Height < height) && (res.Fps < fps || res.Fps <= 30)
}

// Adapts the resolution, rotating it in case
// the video is in the opposite orientation
// width - Original width
// height - Original height
func (res *UserConfigResolution) Adapt(width int32, height int32) UserConfigResolution {
	if (res.Width >= res.Height && width >= height) || (res.Width <= res.Height && width <= height) {
		return *res
	} else {
		return res.Rotate()
	}
}

// Rotares the resolution 90 degrees
func (res *UserConfigResolution) Rotate() UserConfigResolution {
	return UserConfigResolution{
		Width:  res.Height,
		Height: res.Width,
		Fps:    res.Fps,
	}
}

// Picture resolution config
type UserConfigImageResolution struct {
	Width  int32 `json:"width"`  // Width (PX)
	Height int32 `json:"height"` // Height (PX)
}

// Check if resolution is the same or smaller than the original resolution
// width - Original width
// height - Original height
func (res *UserConfigImageResolution) Fits(width int32, height int32) bool {
	return (res.Width < width) && (res.Height < height)
}

// Adapts the resolution, rotating it in case
// the image is in the opposite orientation
// width - Original width
// height - Original height
func (res *UserConfigImageResolution) Adapt(width int32, height int32) UserConfigImageResolution {
	if (res.Width >= res.Height && width >= height) || (res.Width <= res.Height && width <= height) {
		return *res
	} else {
		return res.Rotate()
	}
}

// Rotares the resolution 90 degrees
func (res *UserConfigImageResolution) Rotate() UserConfigImageResolution {
	return UserConfigImageResolution{
		Width:  res.Height,
		Height: res.Width,
	}
}

// User vault configuration data
type UserConfig struct {
	CustomTitle                    string                      `json:"title"`                   // Custom title
	CustomLogo                     string                      `json:"logo"`                    // Custom logo
	CustomCSS                      string                      `json:"css"`                     // Custom CSS code
	MaxTasks                       int32                       `json:"max_tasks"`               // Max number of tasks in parallel
	EncodingThreads                int32                       `json:"encoding_threads"`        // Max encoding threads for FFMPEG
	Resolutions                    []UserConfigResolution      `json:"resolutions"`             // Resolutions to encode (for videos)
	ImageResolutions               []UserConfigImageResolution `json:"image_resolutions"`       // Resolutions to encode (For pictures)
	VideoPreviewsInterval          int32                       `json:"video_previews_interval"` // Video previews interval (seconds)
	InviteLimitPerUser             int32                       `json:"invite_limit"`            // Max number of invites per user
	PreserveOriginalBeforeEncoding bool                        `json:"preserve_originals"`      // Preserve original media before encoding?
}

// User configuration manager
type UserConfigManager struct {
	file  string               // User config file
	cache *UserConfig          // Cache
	lock  *utils.ReadWriteLock // Lock to control access to the file
}

// Initializes user config manager
// base_path - Vault path
func (uc *UserConfigManager) Initialize(base_path string) {
	uc.cache = nil
	uc.file = path.Join(base_path, "user_config.pmv")
	uc.lock = utils.CreateReadWriteLock()
}

// Reads user config
// key - Vault decryption key
// Returns user config data
func (uc *UserConfigManager) Read(key []byte) (*UserConfig, error) {
	uc.lock.StartRead()
	defer uc.lock.EndRead()

	if uc.cache != nil {
		return uc.cache, nil
	}

	if _, err := os.Stat(uc.file); err == nil {
		// Load file
		b, err := os.ReadFile(uc.file)

		if err != nil {
			return nil, err
		}

		bJSON, err := encrypted_storage.DecryptFileContents(b, key)

		if err != nil {
			return nil, err
		}

		var mp UserConfig

		err = json.Unmarshal(bJSON, &mp)

		if err != nil {
			return nil, err
		}

		uc.cache = &mp

		return &mp, nil
	} else if errors.Is(err, os.ErrNotExist) {
		// Default config

		mp := UserConfig{
			MaxTasks:         1,
			EncodingThreads:  0,
			Resolutions:      make([]UserConfigResolution, 0),
			ImageResolutions: make([]UserConfigImageResolution, 0),
		}

		uc.cache = &mp

		return &mp, nil
	} else {
		return nil, err
	}
}

// Writes user configuration
// data - Data to write
// key - Vault encryption key
func (uc *UserConfigManager) Write(data *UserConfig, key []byte) error {
	uc.lock.RequestWrite() // Request write
	defer uc.lock.EndWrite()

	jsonData, err := json.Marshal(data)

	if err != nil {
		return err
	}

	encData, err := encrypted_storage.EncryptFileContents(jsonData, encrypted_storage.AES256_ZIP, key)

	if err != nil {
		return err
	}

	// Create temp file to write it

	tmpFile := GetTemporalFileName("pmv", true)

	err = os.WriteFile(tmpFile, encData, utils.FILE_PERMISSION)

	if err != nil {
		return err
	}

	// Save to original file
	uc.lock.StartWrite()

	err = utils.RenameAndReplace(tmpFile, uc.file)

	uc.cache = data

	return err
}
