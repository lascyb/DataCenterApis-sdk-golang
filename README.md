# DataCenterApis-sdk-golang

data-center-apis 网关的 Go 调用方 SDK。负责 HMAC 签名与 HTTP 调用；业务 path 与字段由调用方按网关文档自行组织。

签名规则与网关一致：`X-Client-Id` / `X-Timestamp` / `X-Nonce` / `X-Signature`，可选 `X-Account`。

## 安装

```shell
go get github.com/lascyb/DataCenterApis-sdk-golang
```

要求 Go 1.21 及以上，无第三方依赖。

## 快速开始

```go
package main

import (
	"context"
	"log"
	"net/http"

	apis "github.com/lascyb/DataCenterApis-sdk-golang"
)

func main() {
	client, err := apis.NewClient("http://127.0.0.1:8080", "test", "your-client-secret",
		apis.WithAccount("default"),
	)
	if err != nil {
		log.Fatal(err)
	}

	var resp map[string]any
	if err := client.Do(context.Background(), http.MethodPost,
		"/jinghui/api/getOrderList",
		map[string]any{"page_num": "1", "page_size": "100"},
		&resp,
	); err != nil {
		log.Fatal(err)
	}
	log.Println(resp)
}
```

## 签名串

用换行符 `\n` 连接，末尾不加换行：

```
{timestamp}
{nonce}
{METHOD}
{path}
{sha256_hex(body)}
```

`path` 为 URL.Path；若有 query 则为 `path?query`。每次请求重新生成 timestamp、nonce 和签名。网络错误可重试；HTTP 401 / 403 不重试。

## License

Apache License 2.0
