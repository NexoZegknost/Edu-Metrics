// Package api giữ đặc tả OpenAPI - hợp đồng giữa backend và frontend.
package api

import _ "embed"

// OpenAPI là nội dung tệp openapi.yaml, được nhúng vào tệp thực thi.
//
//go:embed openapi.yaml
var OpenAPI []byte
