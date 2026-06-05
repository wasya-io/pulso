package presentation

import (
	"api-client/internal/application/command"
	"context"
	"log"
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
	log.Printf("[RequestHandler] SendRequest: Method=%s, URL=%s", input.Request.Method, input.Request.URL)
	result := h.commands.SendRequest(context.Background(), input)
	if result.Response != nil {
		log.Printf("[RequestHandler] Response: StatusCode=%d, BodyLen=%d, Duration=%dms", 
			result.Response.StatusCode, len(result.Response.BodyString), result.Response.DurationMs)
	} else if result.Error != nil {
		log.Printf("[RequestHandler] Error: %s", result.Error.Message)
	}
	return result
}

// GenerateCurl は curl コマンドを生成する
func (h *RequestHandler) GenerateCurl(input command.GenerateCurlInput) command.GenerateCurlOutput {
	return h.commands.GenerateCurl(context.Background(), input)
}
