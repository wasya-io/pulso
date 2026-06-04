package model

// Request は HTTP リクエストの定義を表す
type Request struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	Method      HTTPMethod       `json:"method"`
	URL         string           `json:"url"`         // 最大2048文字
	Headers     []KeyValue       `json:"headers"`     // 最大50個
	QueryParams []KeyValue       `json:"queryParams"` // 最大50個
	Body        *RequestBody     `json:"body"`
	Auth        *AuthConfig      `json:"auth"`
	Variables   []Variable       `json:"variables"`    // Request スコープ変数
	Tests       []Assertion      `json:"tests"`        // テストアサーション
	PreRequests []PreRequestRef  `json:"preRequests"`  // 最大20件
	Extractions []ExtractionRule `json:"extractions"`  // 最大20件
	TimeoutMs   int              `json:"timeoutMs"`    // デフォルト30000
}

// HTTPMethod は HTTP メソッドを表す
type HTTPMethod string

const (
	MethodGET     HTTPMethod = "GET"
	MethodPOST    HTTPMethod = "POST"
	MethodPUT     HTTPMethod = "PUT"
	MethodPATCH   HTTPMethod = "PATCH"
	MethodDELETE  HTTPMethod = "DELETE"
	MethodHEAD    HTTPMethod = "HEAD"
	MethodOPTIONS HTTPMethod = "OPTIONS"
)

// KeyValue はキーと値のペアを表す（ヘッダーやクエリパラメータで使用）
type KeyValue struct {
	Key     string `json:"key"`
	Value   string `json:"value"`
	Enabled bool   `json:"enabled"`
}

// RequestBody はリクエストボディを表す
type RequestBody struct {
	ContentType ContentType `json:"contentType"`
	Content     string      `json:"content"`
}

// ContentType はリクエストボディの Content-Type を表す
type ContentType string

const (
	ContentTypeJSON   ContentType = "application/json"
	ContentTypeForm   ContentType = "application/x-www-form-urlencoded"
	ContentTypePlain  ContentType = "text/plain"
	ContentTypeBinary ContentType = "application/octet-stream"
)

// AuthConfig は認証設定を表す
type AuthConfig struct {
	Type     AuthType `json:"type"`     // "none" | "bearer" | "basic"
	Token    string   `json:"token"`    // Bearer Token
	Username string   `json:"username"` // Basic Auth
	Password string   `json:"password"` // Basic Auth
}

// AuthType は認証方式を表す
type AuthType string

const (
	AuthTypeNone   AuthType = "none"
	AuthTypeBearer AuthType = "bearer"
	AuthTypeBasic  AuthType = "basic"
)

// PreRequestRef はプリリクエストへの参照を表す
type PreRequestRef struct {
	CollectionID string `json:"collectionId"`
	NodeID       string `json:"nodeId"`
}

// ExtractionRule はレスポンスからの値抽出ルールを表す
type ExtractionRule struct {
	JSONPath    string        `json:"jsonPath"`
	VariableKey string        `json:"variableKey"`
	Scope       VariableScope `json:"scope"`
	Persistent  bool          `json:"persistent"` // true: JSON/SQLite に永続化、false: 一時変数
}
