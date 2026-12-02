package models

import (
	"context"
	"time"

	"github.com/geldata/gel-go/geltypes"
)

type StreamFetchResult struct {
	ID                   geltypes.UUID `json:"id" gel:"id"`
	AudioUri             string        `json:"audio_uri" gel:"audio_uri"`
	AudioDurationSeconds int64         `json:"audio_duration_seconds" gel:"audio_duration_seconds"`
	Credits              int64         `json:"credits" gel:"credits"`
	CreatedAt            time.Time     `json:"created_at" gel:"created_at"`
}

func StreamFetch(ctx context.Context, tx geltypes.Tx) ([]StreamFetchResult, error) {
	result := []StreamFetchResult{}

	err := tx.Query(
		ctx,
		`SELECT Stream {
			id,
			audio_uri,
			audio_duration_seconds,
			credits,
			created_at
		}
		FILTER .user.identity = (global ext::auth::ClientTokenIdentity)
		ORDER BY .created_at DESC`,
		&result,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type StreamLatestFetchResult struct {
	ID                   geltypes.UUID `json:"id" gel:"id"`
	AudioURI             string        `json:"audio_uri" gel:"audio_uri"`
	AudioDurationSeconds int64         `json:"audio_duration_seconds" gel:"audio_duration_seconds"`
	Credits              int64         `json:"credits" gel:"credits"`
	User                 struct {
		ID       geltypes.UUID        `json:"id" gel:"id"`
		Username string               `json:"username" gel:"username"`
		ImageURI geltypes.OptionalStr `json:"image_uri" gel:"image_uri"`
	} `json:"user" gel:"user"`
	CreatedAt time.Time `json:"created_at" gel:"created_at"`
}

func StreamLatestFetch(ctx context.Context, tx geltypes.Tx, offset int64, limit int64) ([]StreamLatestFetchResult, error) {
	result := []StreamLatestFetchResult{}

	err := tx.Query(
		ctx,
		`SELECT Stream {
			id,
			audio_uri,
			audio_duration_seconds,
			credits,
			user: {
				id,
				username,
				image_uri
			},
			created_at
		}
		ORDER BY .created_at DESC
		OFFSET <int64>$offset
		LIMIT <int64>$limit`,
		&result,
		map[string]any{
			"offset": offset,
			"limit":  limit,
		},
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type StreamCreateResult struct {
	ID geltypes.UUID `gel:"id"`
}

func StreamCreate(ctx context.Context, tx geltypes.Tx, audioURI string, audioDurationSeconds int64, credits int64, userID geltypes.UUID) (string, error) {
	var result StreamCreateResult

	err := tx.QuerySingle(
		ctx,
		`INSERT Stream {
			audio_uri := <str>$audio_uri,
			audio_duration_seconds := <int64>$audio_duration_seconds,
			credits := <int64>$credits,
			user := (
				select User
				filter .id = <uuid>$user_id
			)
		}`,
		&result,
		map[string]interface{}{
			"audio_uri":              audioURI,
			"audio_duration_seconds": audioDurationSeconds,
			"credits":                credits,
			"user_id":                userID,
		},
	)
	if err != nil {
		return "", err
	}
	return result.ID.String(), nil
}
