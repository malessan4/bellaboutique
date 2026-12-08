package services

import (
	"crypto/sha1"
	"encoding/hex"
	"testing"
)

func TestSignCloudinaryParams(t *testing.T) {
	params := map[string]string{
		"timestamp": "1700000000",
		"folder":    "bellaboutique/products",
		"empty":     "",
	}
	secret := "my-cloudinary-secret"

	expectedInput := "folder=bellaboutique/products&timestamp=1700000000my-cloudinary-secret"
	sum := sha1.Sum([]byte(expectedInput))
	expected := hex.EncodeToString(sum[:])

	got := SignCloudinaryParams(params, secret)
	if got != expected {
		t.Fatalf("expected %s, got %s", expected, got)
	}
}

func TestOptimizeCloudinaryURL(t *testing.T) {
	raw := "https://res.cloudinary.com/demo/image/upload/v1700000000/bellaboutique/products/abc.jpg"
	want := "https://res.cloudinary.com/demo/image/upload/f_auto,q_auto/v1700000000/bellaboutique/products/abc.jpg"

	got := OptimizeCloudinaryURL(raw)
	if got != want {
		t.Fatalf("expected %s, got %s", want, got)
	}

	// Idempotent when already optimized
	if got2 := OptimizeCloudinaryURL(got); got2 != want {
		t.Fatalf("expected idempotent result %s, got %s", want, got2)
	}

	// Leaves non-Cloudinary URLs untouched
	other := "https://example.com/uploads/abc.jpg"
	if got3 := OptimizeCloudinaryURL(other); got3 != other {
		t.Fatalf("expected %s untouched, got %s", other, got3)
	}
}

func TestExtractCloudinaryPublicID(t *testing.T) {
	cases := []struct {
		name  string
		url   string
		cloud string
		want  string
	}{
		{
			name:  "with transformations and version",
			url:   "https://res.cloudinary.com/mycloud/image/upload/f_auto,q_auto/v1700000000/bellaboutique/products/abc123.jpg",
			cloud: "mycloud",
			want:  "bellaboutique/products/abc123",
		},
		{
			name:  "without transformations",
			url:   "https://res.cloudinary.com/mycloud/image/upload/v1700000000/sample.webp",
			cloud: "mycloud",
			want:  "sample",
		},
		{
			name:  "different cloud name",
			url:   "https://res.cloudinary.com/othercloud/image/upload/v1700000000/sample.webp",
			cloud: "mycloud",
			want:  "",
		},
		{
			name:  "non-cloudinary URL",
			url:   "https://bellaboutique.onrender.com/uploads/123.webp",
			cloud: "mycloud",
			want:  "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := ExtractCloudinaryPublicID(tc.url, tc.cloud)
			if got != tc.want {
				t.Fatalf("expected %q, got %q", tc.want, got)
			}
		})
	}
}
