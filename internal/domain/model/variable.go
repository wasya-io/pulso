package model

// Variable はキーと値のペアで環境変数を表現する
type Variable struct {
	Key      string        `json:"key"`      // 英数字・_・- のみ、1〜128文字
	Value    string        `json:"value"`
	IsSecret bool          `json:"isSecret"` // true の場合 SQLite に保存
	Scope    VariableScope `json:"scope"`
}

// VariableScope は Variable が定義されるスコープを表す
type VariableScope string

const (
	ScopeEnvironment VariableScope = "environment"
	ScopeCollection  VariableScope = "collection"
	ScopeFolder      VariableScope = "folder"
	ScopeRequest     VariableScope = "request"
)
