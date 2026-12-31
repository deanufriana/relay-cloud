package openfacts

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func jsonResponse(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"Content-Type": []string{"application/json"}},
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}

func TestClient_Lookup(t *testing.T) {
	t.Run("prefers product_name_id and appends quantity", func(t *testing.T) {
		httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			require.Equal(t, "/api/v2/product/8991234567890.json", r.URL.Path)
			require.NotEmpty(t, r.Header.Get("User-Agent"))
			return jsonResponse(http.StatusOK, `{"status":1,"product":{"product_name":"Indomie Fried Noodles","product_name_id":"Indomie Mi Goreng","quantity":"85 g"}}`), nil
		})}

		c := NewClient(WithHTTPClient(httpClient), WithBaseURLs("https://food.test"))
		name, found, err := c.Lookup(context.Background(), "8991234567890")
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, "Indomie Mi Goreng 85 g", name)
	})

	t.Run("falls back to second endpoint when first misses", func(t *testing.T) {
		httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			if r.URL.Host == "food.test" {
				return jsonResponse(http.StatusNotFound, `{}`), nil
			}
			return jsonResponse(http.StatusOK, `{"status":1,"product":{"product_name":"Sunlight Dish Soap 750ml","quantity":"750ml"}}`), nil
		})}

		c := NewClient(WithHTTPClient(httpClient), WithBaseURLs("https://food.test", "https://products.test"))
		name, found, err := c.Lookup(context.Background(), "8999999123456")
		require.NoError(t, err)
		require.True(t, found)
		require.Equal(t, "Sunlight Dish Soap 750ml", name)
	})

	t.Run("skips non-numeric barcodes without calling upstream", func(t *testing.T) {
		called := false
		httpClient := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
			called = true
			return jsonResponse(http.StatusOK, `{}`), nil
		})}

		c := NewClient(WithHTTPClient(httpClient), WithBaseURLs("https://food.test"))
		name, found, err := c.Lookup(context.Background(), "BRG-001")
		require.NoError(t, err)
		require.False(t, found)
		require.Empty(t, name)
		require.False(t, called)
	})
}
