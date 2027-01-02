// About API models

package models

// Result of the about API
type AboutResult struct {
	Version       string `json:"version"`        // Current version
	LastRelease   string `json:"last_release"`   // Last release
	FFmpegVersion string `json:"ffmpeg_version"` // Current FFmpeg version
}

// Result of the disk usage API
type DiskUsage struct {
	Usage     float32 `json:"usage"`
	Available uint64  `json:"available"`
	Free      uint64  `json:"free"`
	Total     uint64  `json:"total"`
}
