package models

import (
	"context"
	"errors"
	"time"

	"github.com/anandvarma/namegen"
	"github.com/geldata/gel-go/geltypes"
)

var ErrUserNotFound = errors.New("user does not exist")

type UserCreateResult struct {
	ID geltypes.UUID `gel:"id"`
}

func UserCreate(ctx context.Context, tx geltypes.Tx) error {
	generator := namegen.NewWithPostfixId([]namegen.DictType{namegen.Adjectives, namegen.Colors, namegen.Animals}, namegen.Numeric, 4)
	username := generator.Get()

	var result UserCreateResult

	err := tx.QuerySingle(
		ctx,
		`INSERT User {
			username := <str>$username,
			credits := 0,
			identity := (global ext::auth::ClientTokenIdentity)
		}`,
		&result,
		map[string]interface{}{
			"username": username,
		})
	if err != nil {
		return err
	}
	return nil
}

type UserFetchResult struct {
	geltypes.Optional
	ID        geltypes.UUID        `json:"id" gel:"id"`
	Username  string               `json:"username" gel:"username"`
	Credits   int64                `json:"credits" gel:"credits"`
	ImageURI  geltypes.OptionalStr `json:"image_uri" gel:"image_uri"`
	CreatedAt time.Time            `json:"created_at" gel:"created_at"`
}

func UserFetch(ctx context.Context, tx geltypes.Tx) (*UserFetchResult, error) {
	var result UserFetchResult

	err := tx.QuerySingle(
		ctx,
		`SELECT User {
			id,
			username,
			credits,
			image_uri,
			created_at
		}
		FILTER .identity = (global ext::auth::ClientTokenIdentity)`,
		&result,
	)
	if err != nil {
		return nil, err
	}
	if result.Missing() {
		return nil, nil
	}
	return &result, nil
}

type UserDecrementCreditsResult struct {
	geltypes.Optional
	ID geltypes.UUID `gel:"id"`
}

func UserDecrementCredits(ctx context.Context, tx geltypes.Tx, amount int64) error {
	var result UserDecrementCreditsResult

	err := tx.QuerySingle(
		ctx,
		`UPDATE User
		FILTER .identity = (global ext::auth::ClientTokenIdentity)
		SET {
			credits := .credits - <int64>$amount
		}`,
		&result,
		map[string]interface{}{
			"amount": amount,
		},
	)
	if err != nil {
		return err
	}
	if result.Missing() {
		return ErrUserNotFound
	}
	return nil
}

type UserIncrementCreditsResult struct {
	geltypes.Optional
	ID geltypes.UUID `gel:"id"`
}

func UserIncrementCredits(ctx context.Context, tx geltypes.Tx, userID geltypes.UUID, amount int64) error {
	var result UserIncrementCreditsResult

	err := tx.QuerySingle(
		ctx,
		`UPDATE User
		FILTER .id = <uuid>$user_id
		SET {
			credits := .credits + <int64>$amount
		}`,
		&result,
		map[string]interface{}{
			"user_id": userID,
			"amount":  amount,
		},
	)
	if err != nil {
		return err
	}
	if result.Missing() {
		return ErrUserNotFound
	}
	return nil
}

type UserUpdateResult struct {
	geltypes.Optional
	ID geltypes.UUID `gel:"id"`
}

func UserUpdate(ctx context.Context, tx geltypes.Tx, username string) error {
	var result UserUpdateResult

	err := tx.QuerySingle(
		ctx,
		`UPDATE User
		FILTER .identity = (global ext::auth::ClientTokenIdentity)
		SET {
			username := <str>$username
		}`,
		&result,
		map[string]interface{}{
			"username": username,
		},
	)
	if err != nil {
		return err
	}
	if result.Missing() {
		return ErrUserNotFound
	}
	return nil
}

type UserUpdateImageResult struct {
	geltypes.Optional
	ID geltypes.UUID `gel:"id"`
}

func UserUpdateImage(ctx context.Context, tx geltypes.Tx, imageURI string) error {
	var result UserUpdateImageResult

	err := tx.QuerySingle(
		ctx,
		`UPDATE User
		FILTER .identity = (global ext::auth::ClientTokenIdentity)
		SET {
			image_uri := <str>$image_uri
		}`,
		&result,
		map[string]interface{}{
			"image_uri": imageURI,
		},
	)
	if err != nil {
		return err
	}
	if result.Missing() {
		return ErrUserNotFound
	}
	return nil
}
