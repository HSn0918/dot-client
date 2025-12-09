# dot-client

轻量 Go SDK，用于访问 DOT Studio API（默认 `https://dot.mindreset.tech`），支持向指定设备推送文本与图片。

## 安装
```
go get github.com/hsn0918/dot-client
```

## 使用示例
```go
package main

import (
    "context"
    "log"

    dot "github.com/hsn0918/dot-client"
)

func main() {
    client := dot.NewClient("YOUR_API_KEY")
    resp, err := client.SendText(context.Background(), dot.TextRequest{
        DeviceID: "DEVICE_ID",
        Title:    "Hello",
        Message:  "来自 dot-client",
    })
    if err != nil {
        log.Fatal(err)
    }
    log.Println(resp.Message)
}
```

## 图片推送提示
- `Image` 为 base64 PNG，尺寸 296x152，可选 `Border` (0=white, 1=black)。
- `DitherType` 可选 `DIFFUSION` / `ORDERED` / `NONE`，`DitherKernel` 覆盖常见扩散核。
- 使用 `SendImage` 或 `SendDeviceImage` 发送图片；对应文本为 `SendText` / `SendDeviceText`。

## 可选配置
- `WithBaseURL` 覆盖默认域名（测试环境等）。
- `WithResty` 注入 resty 定制（代理、超时、重试等）。

## 错误处理
- API 返回非 200 时会得到 `APIError`，包含 `Code` / `Message`。
- HTTP 层错误将直接返回原始错误。
