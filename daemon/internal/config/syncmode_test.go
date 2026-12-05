package config

import (
	"encoding/json"
	"testing"
)

func TestParseSyncModeStrictAcceptsKnownModes(t *testing.T) {
	cases := []struct {
		in   string
		want SyncMode
	}{
		{"two_way", ModeTwoWay},
		{"upload_only", ModeUploadOnly},
		{"download_only", ModeDownloadOnly},
	}
	for _, tc := range cases {
		t.Run(tc.in, func(t *testing.T) {
			got, err := ParseSyncModeStrict(tc.in)
			if err != nil {
				t.Fatalf("ParseSyncModeStrict(%q) returned error: %v", tc.in, err)
			}
			if got != tc.want {
				t.Fatalf("ParseSyncModeStrict(%q) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

func TestParseSyncModeStrictRejectsUnknownMode(t *testing.T) {
	if _, err := ParseSyncModeStrict("delete_everything"); err == nil {
		t.Fatal("ParseSyncModeStrict accepted an unknown mode; unknown modes must fail closed")
	}
}

func TestSyncModeUnmarshalJSONRejectsUnknownMode(t *testing.T) {
	var mode SyncMode
	if err := json.Unmarshal([]byte(`"delete_everything"`), &mode); err == nil {
		t.Fatal("SyncMode.UnmarshalJSON accepted an unknown mode; it must fail closed")
	}
}

func TestSyncModeUnmarshalJSONAcceptsKnownMode(t *testing.T) {
	var mode SyncMode
	if err := json.Unmarshal([]byte(`"download_only"`), &mode); err != nil {
		t.Fatalf("SyncMode.UnmarshalJSON returned error: %v", err)
	}
	if mode != ModeDownloadOnly {
		t.Fatalf("mode = %v, want download_only", mode)
	}
}
