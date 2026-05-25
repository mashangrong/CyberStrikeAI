//go:build windows

package handler

import (
	"github.com/gin-gonic/gin"
)

// RunCommandWS 在 Windows 上不支持 PTY，返回不支持的错误提示
// Windows 用户可使用 RunCommandStream 流式执行命令（非交互式）
func (h *TerminalHandler) RunCommandWS(c *gin.Context) {
	c.JSON(400, gin.H{
		"error": "WebSocket 交互式终端在 Windows 上不支持，请使用 /terminal/run/stream 流式接口",
		"hint":  "Windows 不支持 PTY (伪终端)，推荐使用 RunCommandStream 实现流式命令执行",
	})
}