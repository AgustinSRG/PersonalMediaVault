// API tools to encrypt files

package tools

import (
	"io"
	"math"
	"os"

	"github.com/AgustinSRG/PersonalMediaVault/backend/core"
	"github.com/AgustinSRG/PersonalMediaVault/backend/utils"
	encrypted_storage "github.com/AgustinSRG/encrypted-storage"
)

// Encrypts original asset file (when uploaded)
// mid - Media ID
// file - Unencrypted file path
// key - Encryption key
// preserve_original - True if the original is being preserved
// second_phase - True if it is the second phase (for original preservation)
// Returns a temporal file with the encrypted contents
// This method also sets the progress in the media assets manager
func EncryptOriginalAssetFile(mid uint64, file string, key []byte, preserve_original bool, second_phase bool) (string, error) {
	encrypted_file := core.GetTemporalFileName("pma", true)

	f, err := os.OpenFile(file, os.O_RDONLY, utils.FILE_PERMISSION)

	if err != nil {
		return "", err
	}

	f_info, err := f.Stat()

	if err != nil {
		_ = f.Close()

		return "", err
	}

	ws, err := encrypted_storage.CreateFileBlockEncryptWriteStream(encrypted_file, utils.FILE_PERMISSION)

	if err != nil {
		_ = f.Close()

		return "", err
	}

	err = ws.Initialize(f_info.Size(), core.ENCRYPTED_BLOCK_MAX_SIZE, key)

	if err != nil {
		_ = ws.Close()
		_ = f.Close()

		_ = os.Remove(encrypted_file)

		return "", err
	}

	finished := false
	buf := make([]byte, 1024*1024)
	bytesEncrypted := float64(0)
	bytesTotal := float64(f_info.Size())

	if bytesTotal == 0 {
		bytesTotal = 1
	}

	for !finished {
		c, err := f.Read(buf)

		if err != nil && err != io.EOF {
			_ = ws.Close()
			_ = f.Close()

			_ = os.Remove(encrypted_file)

			core.GetVault().Media.EndProgress(mid)

			return "", err
		}

		if err == io.EOF {
			finished = true
		}

		if c == 0 {
			continue
		}

		err = ws.Write(buf[:c])

		if err != nil {
			utils.LogError(err)

			_ = ws.Close()
			_ = f.Close()

			core.GetVault().Media.EndProgress(mid)

			_ = os.Remove(encrypted_file)

			return "", err
		}

		bytesEncrypted += float64(c)

		progress_enc := math.Round(bytesEncrypted * 100 / bytesTotal)
		p := int32(progress_enc)
		if preserve_original {
			p = p / 2

			if second_phase {
				p += 50
			}
		}
		core.GetVault().Media.SetProgress(mid, p)
	}

	_ = ws.Close()
	_ = f.Close()

	if !preserve_original || second_phase {
		core.GetVault().Media.EndProgress(mid)
	}

	return encrypted_file, nil
}

// Encrypts media asset file
// file - File to encrypt
// key - Encryption key
// Returns a temporal file with the encrypted contents
func EncryptAssetFile(file string, key []byte) (string, error) {
	encrypted_file := core.GetTemporalFileName("pma", true)

	f, err := os.OpenFile(file, os.O_RDONLY, utils.FILE_PERMISSION)

	if err != nil {
		return "", err
	}

	f_info, err := f.Stat()

	if err != nil {
		_ = f.Close()

		return "", err
	}

	ws, err := encrypted_storage.CreateFileBlockEncryptWriteStream(encrypted_file, utils.FILE_PERMISSION)

	if err != nil {
		_ = f.Close()

		return "", err
	}

	err = ws.Initialize(f_info.Size(), core.ENCRYPTED_BLOCK_MAX_SIZE, key)

	if err != nil {
		_ = ws.Close()
		_ = f.Close()

		_ = os.Remove(encrypted_file)

		return "", err
	}

	finished := false
	buf := make([]byte, 1024*1024)

	for !finished {
		c, err := f.Read(buf)

		if err != nil && err != io.EOF {
			_ = ws.Close()
			_ = f.Close()

			_ = os.Remove(encrypted_file)

			return "", err
		}

		if err == io.EOF {
			finished = true
		}

		if c == 0 {
			continue
		}

		err = ws.Write(buf[:c])

		if err != nil {
			utils.LogError(err)

			_ = ws.Close()
			_ = f.Close()

			_ = os.Remove(encrypted_file)

			return "", err
		}
	}

	_ = ws.Close()
	_ = f.Close()

	return encrypted_file, nil
}

// Encrypts asset file given the data in-memory
// data - Data to encrypt
// key - Encryption key
// Returns the path of a temporal file where the encrypted data is stored
func EncryptAssetData(data []byte, key []byte) (string, error) {
	encrypted_file := core.GetTemporalFileName("pma", true)

	ws, err := encrypted_storage.CreateFileBlockEncryptWriteStream(encrypted_file, utils.FILE_PERMISSION)

	if err != nil {

		return "", err
	}

	err = ws.Initialize(int64(len(data)), core.ENCRYPTED_BLOCK_MAX_SIZE, key)

	if err != nil {
		_ = ws.Close()

		_ = os.Remove(encrypted_file)

		return "", err
	}

	err = ws.Write(data)

	if err != nil {
		utils.LogError(err)

		_ = ws.Close()

		_ = os.Remove(encrypted_file)

		return "", err
	}

	_ = ws.Close()

	return encrypted_file, nil
}
