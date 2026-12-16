package media

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// NoopProcessor stores uploads unchanged. Used when ffmpeg is not installed: the
// video still plays, it just may not have +faststart, a duration or a thumbnail.
type NoopProcessor struct{}

func (NoopProcessor) Process(_ context.Context, raw []byte) ([]byte, *int, []byte, string, error) {
	return raw, nil, nil, "", nil
}

// FFmpegProcessor uses ffmpeg/ffprobe to remux the video with +faststart (so it
// starts playing after a small chunk), read its duration, and extract a
// thumbnail. Every step is best-effort: a failure falls back to the original.
type FFmpegProcessor struct{}

func (FFmpegProcessor) Process(ctx context.Context, raw []byte) ([]byte, *int, []byte, string, error) {
	dir, err := os.MkdirTemp("", "filmera-media-*")
	if err != nil {
		return raw, nil, nil, "", nil
	}
	defer os.RemoveAll(dir)

	input := filepath.Join(dir, "input")
	if err := os.WriteFile(input, raw, 0o600); err != nil {
		return raw, nil, nil, "", nil
	}

	// Downscale to a single <=720p H.264 tier at a quality target (CRF). This shrinks
	// a large upload ~10x (less storage, less viewer bandwidth) while staying
	// universally playable, and +faststart lets it start playing after a small chunk.
	// The scale filter fits inside a 1280x720 box, preserves aspect and never upscales.
	// On success the output is an MP4, so report ".mp4" to keep the stored extension honest.
	processed := raw
	outputExtension := ""
	output := filepath.Join(dir, "output.mp4")
	encode := exec.CommandContext(ctx, "ffmpeg", "-y", "-i", input,
		"-vf", "scale='min(1280,iw)':'min(720,ih)':force_original_aspect_ratio=decrease:force_divisible_by=2",
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "24", "-pix_fmt", "yuv420p",
		"-c:a", "aac", "-b:a", "128k",
		"-movflags", "+faststart", output)
	if err := encode.Run(); err == nil {
		if b, err := os.ReadFile(output); err == nil && len(b) > 0 {
			processed = b
			outputExtension = ".mp4"
		}
	}

	// Duration (seconds, rounded).
	var duration *int
	probe := exec.CommandContext(ctx, "ffprobe", "-v", "error", "-show_entries", "format=duration", "-of", "default=nw=1:nk=1", input)
	if out, err := probe.Output(); err == nil {
		if seconds, err := strconv.ParseFloat(strings.TrimSpace(string(out)), 64); err == nil {
			rounded := int(seconds + 0.5)
			duration = &rounded
		}
	}

	// Thumbnail from ~1s in.
	var thumbnail []byte
	thumbPath := filepath.Join(dir, "thumb.jpg")
	if err := exec.CommandContext(ctx, "ffmpeg", "-y", "-ss", "00:00:01", "-i", input, "-frames:v", "1", "-q:v", "4", thumbPath).Run(); err == nil {
		if b, err := os.ReadFile(thumbPath); err == nil {
			thumbnail = b
		}
	}

	return processed, duration, thumbnail, outputExtension, nil
}

// NewProcessor returns FFmpegProcessor when ffmpeg is on PATH, else NoopProcessor.
func NewProcessor() VideoProcessor {
	if _, err := exec.LookPath("ffmpeg"); err == nil {
		return FFmpegProcessor{}
	}
	return NoopProcessor{}
}
