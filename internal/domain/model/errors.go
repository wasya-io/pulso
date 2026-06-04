package model

// AppError はアプリケーション全体で使用する標準エラー型
type AppError struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Details any       `json:"details,omitempty"`
}

func (e *AppError) Error() string {
	return e.Message
}

// ErrorCode はエラー種別を識別する列挙型
type ErrorCode string

const (
	// バリデーション
	ErrInvalidURL         ErrorCode = "INVALID_URL"
	ErrInvalidVariableKey ErrorCode = "INVALID_VARIABLE_KEY"
	ErrDepthExceeded      ErrorCode = "DEPTH_EXCEEDED"
	ErrNodeNotFound       ErrorCode = "NODE_NOT_FOUND"
	ErrDuplicateName      ErrorCode = "DUPLICATE_NAME"
	ErrLimitExceeded      ErrorCode = "LIMIT_EXCEEDED"

	// Variable 解決
	ErrVariableUndefined   ErrorCode = "VARIABLE_UNDEFINED"
	ErrCircularReference   ErrorCode = "CIRCULAR_REFERENCE"
	ErrUnclosedPlaceholder ErrorCode = "UNCLOSED_PLACEHOLDER"

	// ネットワーク
	ErrTimeout           ErrorCode = "TIMEOUT"
	ErrDNSResolution     ErrorCode = "DNS_RESOLUTION"
	ErrConnectionRefused ErrorCode = "CONNECTION_REFUSED"
	ErrTLSHandshake      ErrorCode = "TLS_HANDSHAKE"

	// 永続化
	ErrJSONParse    ErrorCode = "JSON_PARSE"
	ErrDBConnection ErrorCode = "DB_CONNECTION"
	ErrFileWrite    ErrorCode = "FILE_WRITE"

	// 認証
	ErrEmptyToken       ErrorCode = "EMPTY_TOKEN"
	ErrEmptyCredentials ErrorCode = "EMPTY_CREDENTIALS"

	// 実行
	ErrPreRequestFailed ErrorCode = "PRE_REQUEST_FAILED"
	ErrRefNotFound      ErrorCode = "REF_NOT_FOUND"

	// JSONPath
	ErrJSONPathSyntax   ErrorCode = "JSONPATH_SYNTAX"
	ErrJSONPathNotFound ErrorCode = "JSONPATH_NOT_FOUND"
)

// NewAppError は新しい AppError を生成する
func NewAppError(code ErrorCode, message string, details any) *AppError {
	return &AppError{
		Code:    code,
		Message: message,
		Details: details,
	}
}
