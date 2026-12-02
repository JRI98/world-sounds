package services

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

var DurationRegex = regexp.MustCompile(`size=.*time=(\d+):(\d+):(\d+)\.\d+.*bitrate=.*speed=.*`)

func randomTempFile(prefix, ext string) (string, error) {
	number, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt64))
	if err != nil {
		return "", fmt.Errorf("failed to generate random number: %w", err)
	}
	return filepath.Join(os.TempDir(), fmt.Sprintf("%s-%d.%s", prefix, number.Uint64(), ext)), nil
}

func ProcessAudio(ctx context.Context, reader io.Reader) (string, int64, error) {
	targetFileName, err := randomTempFile("audio", "mp3")
	if err != nil {
		return "", 0, err
	}

	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()

	var stderr bytes.Buffer
	cmd := exec.CommandContext(ctx, "./ffmpeg", "-hide_banner", "-nostats", "-vn", "-i", "-", targetFileName)
	cmd.Stdin = reader
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		_ = os.Remove(targetFileName)
		return "", 0, fmt.Errorf("failed to run ffmpeg: %w", err)
	}

	stderrBytes := stderr.Bytes()

	durationMatch := DurationRegex.FindSubmatch(stderrBytes)
	if len(durationMatch) != 4 {
		_ = os.Remove(targetFileName)
		return "", 0, fmt.Errorf("failed to find duration: `%v`", string(stderrBytes))
	}

	hours, err := strconv.ParseInt(string(durationMatch[1]), 10, 64)
	if err != nil {
		_ = os.Remove(targetFileName)
		return "", 0, fmt.Errorf("failed to parse hours: %w", err)
	}

	minutes, err := strconv.ParseInt(string(durationMatch[2]), 10, 64)
	if err != nil {
		_ = os.Remove(targetFileName)
		return "", 0, fmt.Errorf("failed to parse minutes: %w", err)
	}

	seconds, err := strconv.ParseInt(string(durationMatch[3]), 10, 64)
	if err != nil {
		_ = os.Remove(targetFileName)
		return "", 0, fmt.Errorf("failed to parse seconds: %w", err)
	}

	durationSeconds := hours*3600 + minutes*60 + seconds
	if durationSeconds <= 0 {
		_ = os.Remove(targetFileName)
		return "", 0, fmt.Errorf("failed to find positive duration: `%v`", string(stderrBytes))
	}

	return targetFileName, durationSeconds, nil
}

func ProcessImage(ctx context.Context, reader io.Reader) (string, error) {
	targetFileName, err := randomTempFile("image", "webp")
	if err != nil {
		return "", err
	}

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "./ffmpeg", "-hide_banner", "-nostats", "-i", "-", "-frames:v", "1", targetFileName)
	cmd.Stdin = reader

	if err := cmd.Run(); err != nil {
		_ = os.Remove(targetFileName)
		return "", fmt.Errorf("failed to run ffmpeg: %w", err)
	}

	return targetFileName, nil
}
