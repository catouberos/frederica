package lain

import (
	"context"
	"encoding/json/v2"
	"fmt"
	"io"
	"net/url"
	"time"

	"github.com/catouberos/frederica/lain/models"
	"resty.dev/v3"
)

type LainEndpoint string

const (
	LainURL string = "http://lain.gr.jp/api"

	ProfileEndpoint               = "/voicedb/profile"
	BirthdayEndpoint LainEndpoint = "/voicedb/birthday"
)

type Lain interface {
	GetProfile(context.Context, GetProfileParams) (models.Artist, error)
	GetBirthday(context.Context, GetBirthdayParams) ([]models.Birthday, error)
}

type GetProfileParams struct {
	ID int64 `json:"profile_id"`
}

type GetBirthdayParams struct {
	Month     *time.Month `json:"month"`
	Day       *int        `json:"day"`
	ProfileID *int64      `json:"profile_id"`
	Name      *string     `json:"name"`
}

func NewLainClient() Lain {
	client := resty.New()

	client.AddContentTypeEncoder("application/json", func(w io.Writer, v any) error {
		return json.MarshalWrite(w, v)
	})

	client.AddContentTypeDecoder("application/json", func(w io.Reader, v any) error {
		return json.UnmarshalRead(w, v)
	})

	return &lain{
		client,
	}
}

type lain struct {
	client *resty.Client
}

func (l *lain) GetProfile(ctx context.Context, params GetProfileParams) (models.Artist, error) {
	path, err := url.JoinPath(LainURL, string(ProfileEndpoint))
	if err != nil {
		return models.Artist{}, err
	}

	req := l.client.R().SetContext(ctx).SetQueryParam("profile_id", fmt.Sprint(params.ID))

	var artist models.Artist
	_, err = req.SetResult(&artist).Get(path)
	if err != nil {
		return models.Artist{}, err
	}

	return artist, nil
}

func (l *lain) GetBirthday(ctx context.Context, params GetBirthdayParams) ([]models.Birthday, error) {
	path, err := url.JoinPath(LainURL, string(BirthdayEndpoint))
	if err != nil {
		return nil, err
	}

	req := l.client.R().SetContext(ctx)

	if params.Day != nil {
		req.SetQueryParam("day", fmt.Sprint(*params.Day))
	}

	if params.Month != nil {
		req.SetQueryParam("month", fmt.Sprint(int(*params.Month)))
	}

	if params.ProfileID != nil {
		req.SetQueryParam("profile_id", fmt.Sprint(*params.ProfileID))
	}

	if params.Name != nil {
		req.SetQueryParam("name", *params.Name)
	}

	var birthdays []models.Birthday
	_, err = req.SetResult(&birthdays).Get(path)
	if err != nil {
		return nil, err
	}

	return birthdays, nil
}
