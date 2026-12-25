package locale

import (
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/andreyors/precisekit-go/errs"
	"github.com/andreyors/precisekit-go/locale/internal/store"
)

func emptyData() []byte {
	var b bytes.Buffer
	w := gzip.NewWriter(&b)
	w.Write([]byte("{}"))
	w.Close()
	return b.Bytes()
}

func TestLoad(t *testing.T) {
	ctx := t.Context()
	cause := errors.New("offline")
	var asked []string
	offline := func(_ context.Context, name string) ([]byte, error) {
		asked = append(asked, name)
		return nil, cause
	}
	reset := func() { asked = nil; SetSource(offline) }
	t.Cleanup(func() { SetSource(nil) })

	t.Run("Given built-in locales, When loaded offline, Then the source is not asked", func(t *testing.T) {
		reset()
		if err := Load(ctx, "en-us", "DE-DE", "th-TH"); err != nil || len(asked) != 0 {
			t.Errorf("%v, asked %v", err, asked)
		}
		if err := Load(ctx); err != nil {
			t.Error(err)
		}
	})
	t.Run("Given an unknown tag among others, When loaded, Then nothing is fetched", func(t *testing.T) {
		reset()
		for _, tag := range []string{"", "xx-XX", "fr_FR"} {
			wantErr(t, Load(ctx, "fr-FR", tag), errs.ErrInvalidArgValue)
		}
		if len(asked) != 0 {
			t.Errorf("asked %v", asked)
		}
	})
	t.Run("Given no way to get the data, When loaded, Then the sentinel wraps the cause", func(t *testing.T) {
		reset()
		err := Load(ctx, "fr-FR")
		wantErr(t, err, ErrDataUnavailable)
		wantErr(t, err, cause)
		_, err = localeData("fr-FR")
		wantErr(t, err, ErrDataUnavailable)
	})
	t.Run("Given a source that returns other bytes, When loaded, Then they are refused", func(t *testing.T) {
		SetSource(func(context.Context, string) ([]byte, error) { return emptyData(), nil })
		wantErr(t, Load(ctx, "fr-FR"), ErrDataUnavailable)
	})
	t.Run("Given data loaded ahead, When used in any case, Then it is not fetched again", func(t *testing.T) {
		asked = nil
		store.SetSource(func(_ context.Context, name string) ([]byte, error) {
			asked = append(asked, name)
			return emptyData(), nil
		})
		if err := Load(ctx, "fr-fr", "FR-FR"); err != nil {
			t.Fatal(err)
		}
		d, err := localeData("fr-fr")
		if err != nil || d.Tag != "fr-FR" || len(asked) != 1 {
			t.Errorf("%+v, %v, asked %v", d, err, asked)
		}
		_, err = localeData("xx")
		wantErr(t, err, errs.ErrInvalidArgValue)
	})
}

func TestAllLocales(t *testing.T) {
	t.Run("Given the supported list, When read, Then it holds every locale of Node", func(t *testing.T) {
		all := Supported()
		for _, tag := range []string{"en-US", "de-DE", "th-TH", "vi-VN", "fr-FR", "zh-Hant-TW"} {
			if !slices.Contains(all, tag) {
				t.Errorf("%s is missing", tag)
			}
		}
		got, err := resolve("ZH-hant-tw")
		want(t, got, err, "zh-Hant-TW")
	})
}
