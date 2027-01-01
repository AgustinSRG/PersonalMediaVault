// Media preview cache

package core

import (
	"fmt"
	"sync"

	utils "github.com/AgustinSRG/PersonalMediaVault/backend/utils"
)

// Reduced media information for the API
type MediaListAPIItem struct {
	Id        uint64    `json:"id"`
	Type      MediaType `json:"type"`
	Title     string    `json:"title"`
	Tags      []uint64  `json:"tags"`
	Thumbnail string    `json:"thumbnail"`
	Duration  float64   `json:"duration"`
}

// Media preview cache entry
type MediaPreviewCacheEntry struct {
	is_pending bool // True if pending

	pending_wait_group *sync.WaitGroup // Group to wait for pending

	invalid bool // True if invalid (marked when deleting, but pending)

	prev *MediaPreviewCacheEntry // Previous
	next *MediaPreviewCacheEntry // Next

	media_id uint64            // Media ID
	data     *MediaListAPIItem // Cache actual data
}

// Cache for media previews
type MediaPreviewCache struct {
	vault *Vault

	mutex *sync.Mutex

	cache map[uint64]*MediaPreviewCacheEntry

	first *MediaPreviewCacheEntry
	last  *MediaPreviewCacheEntry

	max_size int
}

// Creates a blank cache
// vault - Reference to the vault
// max_size - Max number of entries
func makeMediaPreviewCache(vault *Vault, max_size int) *MediaPreviewCache {
	res := MediaPreviewCache{
		vault:    vault,
		mutex:    &sync.Mutex{},
		cache:    make(map[uint64]*MediaPreviewCacheEntry),
		first:    nil,
		last:     nil,
		max_size: max_size,
	}

	return &res
}

// Tries to get an entry. If not found, creates one, marks it as pending
func (c *MediaPreviewCache) getEntryOrMarkAsPending(media_id uint64) (result_entry *MediaPreviewCacheEntry, wait_group *sync.WaitGroup) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[media_id]

	var wg *sync.WaitGroup = nil

	if entry == nil {
		// Remove the last element if size has been reached
		if len(c.cache) >= c.max_size {
			if c.last != nil {
				entryToRemove := c.last
				c.removeArbitraryEntry(entryToRemove)
				delete(c.cache, entryToRemove.media_id)
			}
		}

		// Add the new entry at the top

		wg = &sync.WaitGroup{}
		wg.Add(1)

		// Mark as pending
		newEntry := &MediaPreviewCacheEntry{
			is_pending:         true,
			pending_wait_group: wg,
			invalid:            false,
			prev:               nil,
			next:               nil,
			media_id:           media_id,
			data: &MediaListAPIItem{
				Id:        media_id,
				Type:      MediaTypeDeleted,
				Title:     "",
				Thumbnail: "",
				Duration:  0,
				Tags:      make([]uint64, 0),
			},
		}

		// Add to the cache

		if c.max_size > 0 {
			c.cache[media_id] = newEntry
			c.insertOnTop(newEntry)
		}
	} else {
		// Entry exists, but we used the entry, so move it to the first
		c.removeArbitraryEntry(entry)
		c.insertOnTop(entry)
	}

	return entry, wg
}

// Internal method (thread unsafe)
// Removes arbitrary entry from the linked list
func (c *MediaPreviewCache) removeArbitraryEntry(entry *MediaPreviewCacheEntry) {
	next := entry.next
	prev := entry.prev

	if next != nil {
		next.prev = prev
	} else {
		// Is the last element
		c.last = prev
	}

	if prev != nil {
		prev.next = next
	} else {
		// Is the first element
		c.first = next
	}
}

// Internal method (thread unsafe)
// Inserts arbitrary entry in the top of the list
func (c *MediaPreviewCache) insertOnTop(entry *MediaPreviewCacheEntry) {
	if c.first == nil {
		// Empty
		entry.next = nil
		entry.prev = nil
		c.first = entry
		c.last = entry
	} else {
		entry.next = c.first
		entry.prev = nil
		c.first.prev = entry
		c.first = entry
	}
}

// Removes cache entry
func (c *MediaPreviewCache) removeEntry(media_id uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[media_id]

	if entry != nil {
		c.removeArbitraryEntry(entry)
		delete(c.cache, media_id)
	}
}

// Removes cache entry, or marks as invalid if pending
func (c *MediaPreviewCache) RemoveEntryOrMarkInvalid(media_id uint64) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[media_id]

	if entry == nil {
		return
	}

	if entry.is_pending {
		entry.invalid = true
		return
	}

	c.removeArbitraryEntry(entry)
	delete(c.cache, media_id)
}

// Resolves cache entry
func (c *MediaPreviewCache) resolveEntry(media_id uint64, data *MediaListAPIItem) {
	c.mutex.Lock()
	defer c.mutex.Unlock()

	entry := c.cache[media_id]

	if entry == nil {
		return
	}

	entry.is_pending = false
	entry.data = data

	if entry.invalid {
		c.removeArbitraryEntry(entry)
		delete(c.cache, media_id)
	}
}

// Gets media preview from cache of from the vault data
func (c *MediaPreviewCache) GetMediaPreview(media_id uint64, key []byte) (info *MediaListAPIItem, deleted bool) {
	entry, wg := c.getEntryOrMarkAsPending(media_id)

	if entry != nil {
		c.mutex.Lock()
		if entry.is_pending {
			entry_waiter := entry.pending_wait_group

			c.mutex.Unlock()

			entry_waiter.Wait()

			// We waited, now it's ready

			c.mutex.Lock()

			data_tmp := entry.data

			c.mutex.Unlock()

			return data_tmp, false
		} else {
			data_tmp := entry.data

			c.mutex.Unlock()

			return data_tmp, false
		}
	}

	// There is no entry
	// So it was marked as pending
	// We have to fetch the data from the vault

	defer wg.Done()

	result := MediaListAPIItem{
		Id:        media_id,
		Type:      MediaTypeDeleted,
		Title:     "",
		Thumbnail: "",
		Duration:  0,
		Tags:      make([]uint64, 0),
	}

	media := c.vault.Media.AcquireMediaResource(media_id)

	meta, err := media.ReadMetadata(key)

	if err != nil {
		utils.LogError(err)
	}

	if meta == nil {
		c.removeEntry(media_id)
		return &result, true
	}

	result.Type = meta.Type

	result.Title = meta.Title

	if meta.ThumbnailReady {
		result.Thumbnail = "/assets/b/" + fmt.Sprint(media_id) + "/" + fmt.Sprint(meta.ThumbnailAsset) + "/thumbnail.jpg" + "?fp=" + c.vault.Credentials.GetFingerprint()
	} else {
		result.Thumbnail = ""
	}

	result.Duration = meta.MediaDuration

	result.Tags = meta.Tags

	c.vault.Media.ReleaseMediaResource(media_id)

	c.resolveEntry(media_id, &result)

	return &result, false
}
