// Main

package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/AgustinSRG/PersonalMediaVault/backend/api"
	core "github.com/AgustinSRG/PersonalMediaVault/backend/core"
	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	child_process_manager "github.com/AgustinSRG/go-child-process-manager"
)

type BackendOptions struct {
	debug       bool // Debug mode
	logRequests bool

	// Run modes
	daemon      bool
	initialize  bool
	handleTrash bool
	removeTrash bool
	clean       bool
	recover     bool

	// Port + Bind
	port     string
	bindAddr string

	// Lock
	skipLock bool

	// FFmpeg
	ffmpegPath       string
	ffprobePath      string
	ffmpegVideoCodec string

	// Vault
	vaultPath string

	// Temp path
	tempPath            string
	unencryptedTempPath string

	// Preview cache size
	previewsCacheSize int
}

const DEFAULT_PREVIEWS_CACHE_SIZE = 1024

// Program entry point
func main() {
	// Read arguments
	args := os.Args

	options := BackendOptions{
		ffmpegPath:          os.Getenv("FFMPEG_PATH"),
		ffprobePath:         os.Getenv("FFPROBE_PATH"),
		ffmpegVideoCodec:    os.Getenv("FFMPEG_VIDEO_ENCODER"),
		vaultPath:           "./vault",
		tempPath:            "./vault/temp",
		unencryptedTempPath: os.Getenv("TEMP_PATH"),
		port:                "",
		bindAddr:            "",
		previewsCacheSize:   DEFAULT_PREVIEWS_CACHE_SIZE,
	}

	if options.ffmpegPath == "" {
		if runtime.GOOS == "windows" {
			options.ffmpegPath = "/ffmpeg/bin/ffmpeg.exe"
		} else {
			options.ffmpegPath = "/usr/bin/ffmpeg"
		}
	}

	if options.ffprobePath == "" {
		if runtime.GOOS == "windows" {
			options.ffprobePath = "/ffmpeg/bin/ffprobe.exe"
		} else {
			options.ffprobePath = "/usr/bin/ffprobe"
		}
	}

	if options.ffmpegVideoCodec == "" {
		options.ffmpegVideoCodec = os.Getenv("H264_CODEC")
		if options.ffmpegVideoCodec == "" {
			options.ffmpegVideoCodec = core.FFMPEG_DEFAULT_CODEC
		}
	}

	if options.unencryptedTempPath == "" {
		userCacheDir, err := os.UserCacheDir()

		if err != nil {
			utils.LogError(err)
			os.Exit(1)
		}

		options.unencryptedTempPath = path.Join(userCacheDir, "PersonalMediaVault", "temp")
	}

	for i := 1; i < len(args); i++ {
		arg := args[i]

		switch arg {
		case "--debug":
			options.debug = true
		case "--log-requests":
			options.logRequests = true
		case "--help", "-h":
			printHelp()
			return
		case "--version", "-v":
			printVersion()
			return
		case "--daemon", "-d":
			options.daemon = true
		case "--clean", "-c":
			options.clean = true
		case "--cors-insecure":
			api.CORS_INSECURE_MODE_ENABLED = true
		case "--init", "-i":
			options.initialize = true
		case "--skip-lock", "-sl":
			options.skipLock = true
		case "--port", "-p":
			if i == len(args)-1 {
				fmt.Println("The option '--port' requires a value")
				os.Exit(1)
			}
			options.port = args[i+1]
			i++
		case "--launch-tag":
			if i == len(args)-1 {
				fmt.Println("The option '--launch-tag' requires a value")
				os.Exit(1)
			}
			LAUNCHER_TAG = args[i+1]
			i++
		case "--bind", "-b":
			if i == len(args)-1 {
				fmt.Println("The option '--bind' requires a value")
				os.Exit(1)
			}
			options.bindAddr = args[i+1]
			i++
		case "--vault-path", "-vp":
			if i == len(args)-1 {
				fmt.Println("The option '--vault-path' requires a value")
				os.Exit(1)
			}
			options.vaultPath = args[i+1]
			options.tempPath = path.Join(options.vaultPath, "temp")
			i++
		case "--fix-consistency":
			utils.LogWarning("The '--fix-consistency' option is deprecated. Please use '--remove-trash' instead.")
		case "--check-trash":
			options.handleTrash = true
		case "--remove-trash":
			options.handleTrash = true
			options.removeTrash = true
		case "--recover":
			options.recover = true
		case "--cache-size":
			if i == len(args)-1 {
				fmt.Println("The option '--cache-size' requires a value")
				os.Exit(1)
			}

			cacheSize, err := strconv.Atoi(args[i+1])

			if err != nil {
				fmt.Println("The option '--cache-size' requires a valid integer as an argument")
				os.Exit(1)
			}

			options.previewsCacheSize = cacheSize
			i++
		default:
			fmt.Println("Invalid argument: " + arg)
			os.Exit(1)
		}
	}

	if options.daemon || options.clean || options.initialize || options.handleTrash {
		if !options.skipLock {
			// Setup lockfile
			if !TryLockVault(options.vaultPath) {
				fmt.Println("Error: The vault is already in use. If this is not true, please remove the file vault.lock in your vault folder.")
				os.Exit(4)
			}
		}
	}

	core.SetTempFilesPath(options.tempPath) // Set temporal files path

	if options.initialize {
		core.InitializeCredentialsPath(options.vaultPath)
	}

	if options.clean {
		utils.LogInfo("Cleaning vault temporal files...")
		core.ClearTemporalFilesPath()
	}

	if options.handleTrash {
		utils.LogInfo("Handling trash files...")
		core.FindAndHandleTrashFiles(options.vaultPath, options.removeTrash)
	}

	if options.daemon {
		err := child_process_manager.InitializeChildProcessManager()
		if err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}
		defer child_process_manager.DisposeChildProcessManager() //nolint:errcheck

		if _, err := os.Stat(options.ffmpegPath); err != nil {
			fmt.Println("Error: Could not find 'ffmpeg' at specified location: " + options.ffmpegPath)
			os.Exit(1)
		}

		if _, err := os.Stat(options.ffprobePath); err != nil {
			fmt.Println("Error: Could not find 'ffprobe' at specified location: " + options.ffprobePath)
			os.Exit(1)
		}

		core.SetFFMPEGBinaries(options.ffmpegPath, options.ffprobePath, options.ffmpegVideoCodec) // Set FFMPEG paths and codecs

		utils.SetDebugLogEnabled(options.debug)         // Log debug mode
		utils.SetRequestLogEnabled(options.logRequests) // Log requests

		// Create and initialize vault

		vault := core.Vault{}
		err = vault.Initialize(options.vaultPath, options.previewsCacheSize)

		if err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}

		absolutePath, err := filepath.Abs(options.vaultPath)

		if err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}

		utils.LogInfo("Loaded vault: " + absolutePath)

		core.SetVault(&vault)

		options.unencryptedTempPath = path.Join(options.unencryptedTempPath, vault.Credentials.GetFingerprint())

		core.SetUnencryptedTempFilesPath(options.unencryptedTempPath)

		if options.clean {
			utils.LogInfo("Cleaning unencrypted temporal files...")
			core.ClearUnencryptedTempFilesPath()
		}

		if options.recover {
			utils.LogInfo("Recovering assets...")
			core.RecoverVaultAssets(&vault)
		}

		// Create and run HTTP server
		api.RunHTTPServer(options.port, options.bindAddr, false)
	} else if options.clean || options.recover {
		vault := core.Vault{}
		err := vault.Initialize(options.vaultPath, options.previewsCacheSize)

		if err != nil {
			fmt.Println("Error: " + err.Error())
			os.Exit(1)
		}

		options.unencryptedTempPath = path.Join(options.unencryptedTempPath, vault.Credentials.GetFingerprint())

		core.SetUnencryptedTempFilesPath(options.unencryptedTempPath)

		if options.clean {
			utils.LogInfo("Cleaning unencrypted temporal files...")
			core.ClearUnencryptedTempFilesPath()
		}

		if options.recover {
			utils.LogInfo("Recovering assets...")
			core.RecoverVaultAssets(&vault)
		}

		return
	} else if options.initialize || options.handleTrash {
		return
	} else {
		printHelp()
	}
}

// Prints help to standard output
func printHelp() {
	fmt.Println("Usage: pmvd [OPTIONS]")
	fmt.Println("    OPTIONS:")
	fmt.Println("        --help, -h                 Prints command line options.")
	fmt.Println("        --version, -v              Prints version.")
	fmt.Println("        --daemon, -d               Runs backend daemon.")
	fmt.Println("        --init, -i                 Initializes the vault. Asks for username and password.")
	fmt.Println("        --clean, -c                Cleans temporal path before starting the daemon.")

	fmt.Println("        --port -p <port>           Sets the listening port. By default 80 (or 443 if using SSL).")
	fmt.Println("        --bind -b <bind-addr>      Sets the bind address. By default it binds all interfaces.")
	fmt.Println("        --vault-path, -vp <path>   Sets the data storage path for the vault.")
	fmt.Println("        --cache-size <size>        Sets the LRU cache size. By default is can hold 1024 elements.")

	fmt.Println("    DEBUG OPTIONS:")
	fmt.Println("        --skip-lock                Ignores vault lockfile.")
	fmt.Println("        --check-trash              Checks the vault (at startup) in order to find trash files.")
	fmt.Println("                                   This option requires the vault credentials passed in the environment variables")
	fmt.Println("                                   VAULT_USER and VAULT_PASSWORD, in order to decrypt the vault files.")
	fmt.Println("        --remove-trash             Removes the trash files. Combine this option with --check-trash.")
	fmt.Println("        --recover                  Recovers non-indexed media assets.")
	fmt.Println("        --debug                    Enables debug mode.")
	fmt.Println("        --log-requests             Enables logging requests to standard output.")
	fmt.Println("        --cors-insecure            Allows all CORS requests (insecure, for development).")
	fmt.Println("        --launch-tag <tag>         Sets launcher tag (for launcher use).")
	fmt.Println("    ENVIRONMENT VARIABLES:")
	fmt.Println("        FFMPEG_PATH                Path to ffmpeg binary.")
	fmt.Println("        FFPROBE_PATH               Path to ffprobe binary.")
	fmt.Println("        FFMPEG_VIDEO_ENCODER       Name of the ffmpeg video encoder.")
	fmt.Println("        TEMP_PATH                  Temporal path to store things like uploaded files or to use for FFMPEG encoding.")
	fmt.Println("                                   Note: It should be in a different filesystem if the vault is stored in an unsafe environment.")
	fmt.Println("                                   By default, this will be stored in ~/.pmv/temp")
	fmt.Println("        FRONTEND_PATH              Path to static frontend.")
	fmt.Println("        SSL_CERT                   HTTPS certificate (.pem) path.")
	fmt.Println("        SSL_KEY                    HTTPS private key (.pem) path.")
	fmt.Println("        USING_PROXY                Set to 'YES' if you are using a reverse proxy.")
	fmt.Println("        VAULT_INITIAL_USER         The initial vault username to set if the vault folder is empty.")
	fmt.Println("        VAULT_INITIAL_PASSWORD     The initial vault password to set if the vault folder is empty.")
	fmt.Println("    SEMANTIC SEARCH CONFIG (ENV VARIABLES):")
	fmt.Println("        SEMANTIC_SEARCH_ENABLED    Set it to 'YES' to enable semantic search.")
	fmt.Println("                                   The rest of the options must be configured. Otherwise you will get an error.")
	fmt.Println("        SSE_BIN_PATH               Path to the semantic search engine binary (pmv-sse).")
	fmt.Println("        SSE_MODEL_PATH             Path to the OpenClip model (must be ONNX-compatible)")
	fmt.Println("        SSE_IMAGE_SIZE_LIMIT_MB    Limit on size (MB) before the images are discarded from being encoded for semantic search.")
	fmt.Println("                                   By default: 20 MB")
}

// Prints version to standard output
func printVersion() {
	fmt.Println("---------------------------------------------------")
	fmt.Println("-  _____    __  __  __      __")
	fmt.Println("- |  __ \\  |  \\/  | \\ \\    / /")
	fmt.Println("- | |__) | | \\  / |  \\ \\  / /")
	fmt.Println("- |  ___/  | |\\/| |   \\ \\/ /")
	fmt.Println("- | |      | |  | |    \\  /")
	fmt.Println("- |_|      |_|  |_|     \\/")
	fmt.Println("---------------------------------------------------")
	fmt.Println("- Personal Media Vault (Backend)")
	fmt.Println("- Version " + utils.BACKEND_VERSION)
	fmt.Println("- https://github.com/AgustinSRG/PersonalMediaVault")
	fmt.Println("---------------------------------------------------")
}
