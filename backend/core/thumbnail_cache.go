// Album thumbnail cache

package core

import (
	"sync"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Album thumbnail cache entry
type ThumbnailCacheEntry struct {
	is_pending bool // True if pending

	pending_wait_group *sync.WaitGroup // Group to wait for pending

	invalid bool // True if invalid (marked when deleting, but pending)

	has_thumbnail       bool   // Has thumbnail?
	has_asset_thumbnail bool   // Has asset thumbnail?
	media               uint64 // First media of the album
	asset               uint64 // Thumbnail asset
}

// Cache for album thumbnails
type ThumbnailCache struct {
	vault *Vault
	mutex *sync.Mutex
	cache map[uint64]*ThumbnailCacheEntry
}

// Creates a blank cache
func makeThumbnailCache(vault *Vault) *ThumbnailCache {
	res := ThumbnailCache{
		vault: vault,
		mutex: &sync.Mutex{},
		cache: make(map[uint64]*ThumbnailCacheEntry),
	}

	return &res
}

// Tries to get an entry. If not found, creates one, marks it as pending
func (c *ThumbnailCache) getEntryOrMarkAsPending(album uint64) (result_entry *ThumbnailCacheEntry, wait_group *sync.WaitGroup) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[album]

	var wg *sync.WaitGroup = nil

	if entry == nil {
		wg = &sync.WaitGroup{}
		wg.Add(1)

		// Mark as pending
		c.cache[album] = &ThumbnailCacheEntry{
			is_pending:          true,
			pending_wait_group:  wg,
			invalid:             false,
			has_thumbnail:       false,
			has_asset_thumbnail: false,
			media:               0,
			asset:               0,
		}
	}

	return entry, wg
}

// Removes cache entry
func (c *ThumbnailCache) removeEntry(album uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	delete(c.cache, album)
}

// Removes cache entry, or marks as invalid if pending
func (c *ThumbnailCache) RemoveEntryOrMarkInvalid(album uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[album]

	if entry == nil {
		return
	}

	if entry.is_pending {
		entry.invalid = true
		return
	}

	delete(c.cache, album)
}

// Resolves cache entry
func (c *ThumbnailCache) resolveEntry(album uint64, has_thumbnail bool, media uint64, asset uint64, has_asset_thumbnail bool) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[album]

	if entry == nil {
		return
	}

	entry.is_pending = false

	entry.has_thumbnail = has_thumbnail
	entry.media = media
	entry.asset = asset
	entry.has_asset_thumbnail = has_asset_thumbnail

	if entry.invalid {
		delete(c.cache, album)
	}
}

// Gets the album thumbnail asset from cache of the vault data
func (c *ThumbnailCache) GetAlbumThumbnail(album uint64, key []byte) (has_thumbnail bool, media uint64, asset uint64, has_asset_thumbnail bool) {
	entry, wg := c.getEntryOrMarkAsPending(album)

	if entry != nil {
		c.mutex.Lock()
		if entry.is_pending {
			entry_waiter := entry.pending_wait_group

			c.mutex.Unlock()

			entry_waiter.Wait()

			// We waited, now it's ready

			c.mutex.Lock()

			has_thumbnail_tmp := entry.has_thumbnail
			media_tmp := entry.media
			asset_tmp := entry.asset
			is_asset_thumb := entry.has_asset_thumbnail

			c.mutex.Unlock()

			return has_thumbnail_tmp, media_tmp, asset_tmp, is_asset_thumb
		} else {
			has_thumbnail_tmp := entry.has_thumbnail
			media_tmp := entry.media
			asset_tmp := entry.asset
			is_asset_thumb := entry.has_asset_thumbnail

			c.mutex.Unlock()

			return has_thumbnail_tmp, media_tmp, asset_tmp, is_asset_thumb
		}
	}

	// There is no entry
	// So it was marked as pending
	// We have to fetch the data from the vault

	defer wg.Done()

	albumsData, err := c.vault.Albums.ReadData(key)

	if err != nil {
		c.removeEntry(album)
		return false, 0, 0, false
	}

	albumData := albumsData.Albums[album]

	if albumData == nil {
		c.removeEntry(album)
		return false, 0, 0, false
	}

	if albumData.Thumbnail != nil {
		c.resolveEntry(album, true, 0, *albumData.Thumbnail, true)
		return true, 0, *albumData.Thumbnail, true
	}

	if len(albumData.List) == 0 {
		// No thumbnail
		c.resolveEntry(album, false, 0, 0, false)
		return false, 0, 0, false
	}

	firstMediaId := albumData.List[0]

	firstMedia := c.vault.Media.AcquireMediaResource(firstMediaId)

	meta, err := firstMedia.ReadMetadata(key)

	c.vault.Media.ReleaseMediaResource(firstMediaId)

	if err != nil {
		utils.LogError(err)
	}

	if meta == nil {
		// Not found media
		c.removeEntry(album)
		return false, 0, 0, false
	}

	has_thumbnail = meta.ThumbnailReady
	thumbnail_asset := meta.ThumbnailAsset

	c.resolveEntry(album, has_thumbnail, firstMediaId, thumbnail_asset, false)
	return has_thumbnail, firstMediaId, thumbnail_asset, false
}
