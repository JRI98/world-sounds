package models

import (
	"context"
	"errors"
	"time"

	"github.com/geldata/gel-go/geltypes"
)

var ErrBidNotFound = errors.New("bid does not exist")

type BidCreateResult struct {
	ID geltypes.UUID `gel:"id"`
}

func BidCreate(ctx context.Context, tx geltypes.Tx, audioURI string, audioDurationSeconds int64, credits int64) (string, error) {
	var result BidCreateResult

	err := tx.QuerySingle(
		ctx,
		`INSERT Bid {
			audio_uri := <str>$audio_uri,
			audio_duration_seconds := <int64>$audio_duration_seconds,
			credits := <int64>$credits,
			user := (
				select User
				filter .identity = (global ext::auth::ClientTokenIdentity)
			)
		}`,
		&result,
		map[string]interface{}{
			"audio_uri":              audioURI,
			"audio_duration_seconds": audioDurationSeconds,
			"credits":                credits,
		},
	)
	if err != nil {
		return "", err
	}
	return result.ID.String(), nil
}

type BidsFetchResult struct {
	ID                   geltypes.UUID `json:"id" gel:"id"`
	AudioURI             string        `json:"audio_uri" gel:"audio_uri"`
	AudioDurationSeconds int64         `json:"audio_duration_seconds" gel:"audio_duration_seconds"`
	Credits              int64         `json:"credits" gel:"credits"`
	CreatedAt            time.Time     `json:"created_at" gel:"created_at"`
}

func BidsFetch(ctx context.Context, tx geltypes.Tx) ([]BidsFetchResult, error) {
	result := []BidsFetchResult{}

	err := tx.Query(
		ctx,
		`SELECT Bid {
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

type BidsTopFetchResult struct {
	ID                   geltypes.UUID `json:"id" gel:"id"`
	AudioDurationSeconds int64         `json:"audio_duration_seconds" gel:"audio_duration_seconds"`
	Credits              int64         `json:"credits" gel:"credits"`
	CreatedAt            time.Time     `json:"created_at" gel:"created_at"`
	User                 struct {
		ID       geltypes.UUID        `json:"id" gel:"id"`
		Username string               `json:"username" gel:"username"`
		ImageURI geltypes.OptionalStr `json:"image_uri" gel:"image_uri"`
	} `json:"user" gel:"user"`
}

func BidsTopFetch(ctx context.Context, tx geltypes.Tx) ([]BidsTopFetchResult, error) {
	result := []BidsTopFetchResult{}

	err := tx.Query(
		ctx,
		`SELECT Bid {
			id,
			audio_duration_seconds,
			credits,
			created_at,
			user: {
				id,
				username,
				image_uri
			}
		}
		ORDER BY .credits / .audio_duration_seconds DESC THEN .created_at ASC`,
		&result,
	)
	if err != nil {
		return nil, err
	}
	return result, nil
}

type BidsTopDequeueResult struct {
	geltypes.Optional
	ID                   geltypes.UUID `gel:"id"`
	AudioURI             string        `gel:"audio_uri"`
	AudioDurationSeconds int64         `gel:"audio_duration_seconds"`
	Credits              int64         `gel:"credits"`
	User                 struct {
		ID geltypes.UUID `gel:"id"`
	} `gel:"user"`
}

type BidsTopDequeueReturn struct {
	ID                   geltypes.UUID `json:"id"`
	AudioURI             string        `json:"audio_uri"`
	AudioDurationSeconds int64         `json:"audio_duration_seconds"`
	Credits              int64         `json:"credits"`
	UserID               geltypes.UUID `json:"user_id"`
}

func BidsTopDequeue(ctx context.Context, tx geltypes.Tx) (*BidsTopDequeueReturn, error) {
	result := BidsTopDequeueResult{}

	err := tx.QuerySingle(
		ctx,
		`WITH
			bid := (
				DELETE Bid
				ORDER BY .credits / .audio_duration_seconds DESC THEN .created_at ASC
				LIMIT 1
			)
		SELECT bid {
			id,
			audio_uri,
			audio_duration_seconds,
			credits,
			user: {
				id
			}
		}`,
		&result,
	)
	if err != nil {
		return nil, err
	}
	if result.Missing() {
		return nil, nil
	}
	return &BidsTopDequeueReturn{
		ID:                   result.ID,
		AudioURI:             result.AudioURI,
		AudioDurationSeconds: result.AudioDurationSeconds,
		Credits:              result.Credits,
		UserID:               result.User.ID,
	}, nil
}

type BidDeleteResult struct {
	geltypes.Optional
	ID      geltypes.UUID `gel:"id"`
	Credits int64         `gel:"credits"`
	User    struct {
		ID geltypes.UUID `gel:"id"`
	} `gel:"user"`
}

func BidDelete(ctx context.Context, tx geltypes.Tx, bidID geltypes.UUID) (*BidDeleteResult, error) {
	var result BidDeleteResult

	err := tx.QuerySingle(
		ctx,
		`WITH
			deleted := (
				DELETE Bid
				FILTER .id = <uuid>$bid_id AND .user.identity = (global ext::auth::ClientTokenIdentity)
			)
		SELECT deleted {
			id,
			credits,
			user: {
				id
			}
		}`,
		&result,
		map[string]interface{}{
			"bid_id": bidID,
		},
	)
	if err != nil {
		return nil, err
	}
	if result.Missing() {
		return nil, ErrBidNotFound
	}
	return &result, nil
}
