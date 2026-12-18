// Package version giữ phiên bản phần mềm (SemVer). Có thể ghi đè khi build:
//
//	go build -ldflags "-X github.com/NexoZegknost/Edu-Metrics/backend/internal/version.Version=0.2.0"
package version

// Version là phiên bản hiện tại của EduMetrics.
var Version = "0.4.0"
