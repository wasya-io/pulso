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
	log.Printf("SendRequest called: CollectionID=%s, NodeID=%s, Method=%s, URL=%s", 
		input.CollectionID, input.NodeID, input.Request.Method, input.Request.URL)
	result := h.commands.SendRequest(context.Background(), input)
	if result.Response != nil {
		log.Printf("SendRequest result: StatusCode=%d, BodyLen=%d, Body=%s", 
			result.Response.StatusCode, len(result.Response.Body), string(result.Response.Body))
	} else {
		log.Printf("SendRequest result: Error=%v, Response=nil", result.Error)
	}
	return result
}

// GenerateCurl は curl コマンドを生成する
func (h *RequestHandler) GenerateCurl(input command.GenerateCurlInput) command.GenerateCurlOutput {
	return h.commands.GenerateCurl(context.Background(), input)
}
