// Utils to create a test vault

package test_utils

import (
	"os"
	"path"
	"runtime"
	"sync"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	child_process_manager "github.com/AgustinSRG/go-child-process-manager"
	"github.com/gorilla/mux"
)

var vaultMutex = &sync.Mutex{}
var testVaultInitialized = false
var testVaultKey []byte

var apiRouter *mux.Router

// Initializes the test vault
func InitializeTestVault() error {
	vaultMutex.Lock()
	defer vaultMutex.Unlock()

	if testVaultInitialized {
		return nil
	}

	_ = os.RemoveAll("test-vault") // Remove test vault before starting

	err := child_process_manager.InitializeChildProcessManager()

	if err != nil {
		return err
	}

	ffmpegPath := os.Getenv("FFMPEG_PATH")
	if ffmpegPath == "" {
		if runtime.GOOS == "windows" {
			ffmpegPath = "C:\\\\ffmpeg\\bin\\ffmpeg.exe"
		} else {
			ffmpegPath = "/usr/bin/ffmpeg"
		}
	}

	ffprobePath := os.Getenv("FFPROBE_PATH")

	if ffprobePath == "" {
		if runtime.GOOS == "windows" {
			ffprobePath = "C:\\\\ffmpeg\\bin\\ffprobe.exe"
		} else {
			ffprobePath = "/usr/bin/ffprobe"
		}
	}

	ffmpegVideoCodec := os.Getenv("FFMPEG_VIDEO_ENCODER")

	if ffmpegVideoCodec == "" {
		ffmpegVideoCodec = os.Getenv("H264_CODEC")
		if ffmpegVideoCodec == "" {
			ffmpegVideoCodec = core.FFMPEG_DEFAULT_CODEC
		}
	}

	core.SetFFMPEGBinaries(ffmpegPath, ffprobePath, ffmpegVideoCodec) // Set FFMPEG paths

	if os.Getenv("LOG_DEBUG") == "YES" {
		utils.SetDebugLogEnabled(true) // Log debug mode
	}

	if os.Getenv("LOG_REQUESTS") == "YES" {
		utils.SetRequestLogEnabled(true) // Log requests
	}

	core.SetTempFilesPath(path.Join("test-vault", "temp"))

	core.ClearTemporalFilesPath()

	vault := core.Vault{}
	err = vault.Initialize("test-vault", 2)

	if err != nil {
		return err
	}

	testVaultInitialized = true

	core.SetVault(&vault)

	core.SetUnencryptedTempFilesPath("temp")

	core.ClearUnencryptedTempFilesPath()

	apiRouter = api.RunHTTPServer("", "", true)

	initialUser := os.Getenv("VAULT_INITIAL_USER")

	if initialUser == "" {
		initialUser = core.VAULT_DEFAULT_USER
	}

	initialPassword := os.Getenv("VAULT_INITIAL_PASSWORD")

	if initialPassword == "" {
		initialPassword = core.VAULT_DEFAULT_PASSWORD
	}

	key, _, _, err := vault.Credentials.UnlockVault(initialUser, initialPassword)

	if err != nil {
		return err
	}

	testVaultKey = key

	return nil
}
