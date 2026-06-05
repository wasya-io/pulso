package presentation

import (
	"encoding/json"
	"log"
)

// LoggerHandler は フロントエンドからのログを受け取る
type LoggerHandler struct{}

// NewLoggerHandler は新しい LoggerHandler を生成する
func NewLoggerHandler() *LoggerHandler {
	return &LoggerHandler{}
}

// LogLevel はログレベルを表す型
type LogLevel string

const (
	LogLevelDebug LogLevel = "debug"
	LogLevelInfo  LogLevel = "info"
	LogLevelWarn  LogLevel = "warn"
	LogLevelError LogLevel = "error"
)

// LogInput はフロントエンドから受け取るログ情報
type LogInput struct {
	Level   LogLevel               `json:"level"`
	Message string                 `json:"message"`
	Data    map[string]interface{} `json:"data,omitempty"`
}

// Log はフロントエンドからのログを記録する
func (h *LoggerHandler) Log(input LogInput) {
	prefix := "[FRONTEND]"
	
	// Data がある場合は JSON 形式で整形
	if len(input.Data) > 0 {
		dataJSON, err := json.MarshalIndent(input.Data, "", "  ")
		if err != nil {
			log.Printf("%s [%s] %s (data serialization error: %v)", prefix, input.Level, input.Message, err)
		} else {
			log.Printf("%s [%s] %s\nData: %s", prefix, input.Level, input.Message, string(dataJSON))
		}
	} else {
		log.Printf("%s [%s] %s", prefix, input.Level, input.Message)
	}
}

// Debug はデバッグレベルのログを記録する（簡易メソッド）
func (h *LoggerHandler) Debug(message string, data map[string]interface{}) {
	h.Log(LogInput{
		Level:   LogLevelDebug,
		Message: message,
		Data:    data,
	})
}

// Info は情報レベルのログを記録する（簡易メソッド）
func (h *LoggerHandler) Info(message string, data map[string]interface{}) {
	h.Log(LogInput{
		Level:   LogLevelInfo,
		Message: message,
		Data:    data,
	})
}

// Warn は警告レベルのログを記録する（簡易メソッド）
func (h *LoggerHandler) Warn(message string, data map[string]interface{}) {
	h.Log(LogInput{
		Level:   LogLevelWarn,
		Message: message,
		Data:    data,
	})
}

// Error はエラーレベルのログを記録する（簡易メソッド）
func (h *LoggerHandler) Error(message string, data map[string]interface{}) {
	h.Log(LogInput{
		Level:   LogLevelError,
		Message: message,
		Data:    data,
	})
}
