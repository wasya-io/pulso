package presentation

import (
	"api-client/internal/application/command"
	"context"
)

// RequestHandler はリクエスト関連の Wails バインディングを提供する
type RequestHandler struct {
	commands *command.RequestCommands
}

// NewRequestHandler は新しい RequestHandler を生成する
func NewRequestHandler(commands *command.RequestCommands) *RequestHandler {
	return &RequestHandler{
		commands: commands,
	}
}

// SendRequest はリクエストを送信する
func (h *RequestHandler) SendRequest(input command.SendRequestInput) command.SendRequestOutput {
	return h.commands.SendRequest(context.Background(), input)
}

// GenerateCurl は curl コマンドを生成する
func (h *RequestHandler) GenerateCurl(input command.GenerateCurlInput) command.GenerateCurlOutput {
	return h.commands.GenerateCurl(context.Background(), input)
}
