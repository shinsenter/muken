// Copyright 2026 Mai Nhut Tan
// SPDX-License-Identifier: Apache-2.0

package muken

import (
	"os"
	"strings"
	"testing"
)

func contains(t *testing.T, file string, want ...string) {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	for _, text := range want {
		if !strings.Contains(string(data), text) {
			t.Errorf("%s does not contain %q", file, text)
		}
	}
}

func TestDistBuildsSevenPlatforms(t *testing.T) {
	contains(t, "Makefile",
		"PLATFORMS := linux/amd64 linux/arm64 linux/arm darwin/amd64 darwin/arm64 windows/amd64 windows/arm64",
		"for target in $(PLATFORMS)", "CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath")
}

func TestImageUsesTheLatestBase(t *testing.T) {
	contains(t, "src/Dockerfile", "ARG ALPINE_VERSION=latest", "FROM alpine:${ALPINE_VERSION} AS cli", "apk upgrade --no-cache")
}
