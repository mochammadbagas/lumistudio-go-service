package storage

import "testing"

func TestS3Storage_IsManagedURL(t *testing.T) {
	store := &s3Storage{
		bucket:    "lumi-media",
		publicURL: "https://cdn.lumistudio.id",
		endpoint:  "https://acct123.r2.cloudflarestorage.com",
		region:    "auto",
	}

	tests := []struct {
		name string
		url  string
		want bool
	}{
		{
			name: "managed public CDN URL",
			url:  "https://cdn.lumistudio.id/avatar_01ABC.png",
			want: true,
		},
		{
			name: "managed R2 path-style endpoint URL",
			url:  "https://acct123.r2.cloudflarestorage.com/lumi-media/avatar_01ABC.png",
			want: true,
		},
		{
			name: "managed AWS S3 regional virtual-hosted URL",
			url:  "https://lumi-media.s3.ap-southeast-1.amazonaws.com/avatar_01ABC.png",
			want: true,
		},
		{
			name: "managed AWS S3 legacy virtual-hosted URL",
			url:  "https://lumi-media.s3.amazonaws.com/avatar_01ABC.png",
			want: true,
		},
		{
			name: "reject foreign host with matching bucket path",
			url:  "https://example.com/lumi-media/avatar_01ABC.png",
			want: false,
		},
		{
			name: "reject foreign host mimicking s3 subdomain",
			url:  "https://lumi-media.s3.attacker.com/avatar_01ABC.png",
			want: false,
		},
		{
			name: "reject public URL host with wrong scheme",
			url:  "http://cdn.lumistudio.id/avatar_01ABC.png",
			want: false,
		},
		{
			name: "reject R2 endpoint URL for different bucket",
			url:  "https://acct123.r2.cloudflarestorage.com/other-bucket/avatar_01ABC.png",
			want: false,
		},
		{
			name: "reject unrelated Unsplash URL",
			url:  "https://images.unsplash.com/photo-123.jpg",
			want: false,
		},
		{
			name: "reject public URL prefix spoofing host",
			url:  "https://cdn.lumistudio.id.evil.com/avatar_01ABC.png",
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := store.isManagedURL(tt.url); got != tt.want {
				t.Errorf("isManagedURL(%q) = %v, want %v", tt.url, got, tt.want)
			}
		})
	}
}
