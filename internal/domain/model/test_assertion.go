package model

// Assertion はレスポンスに対するテストアサーションを表す
type Assertion struct {
	Name       string       `json:"name"`
	Target     AssertTarget `json:"target"`     // "status" | "header" | "jsonpath"
	Expression string       `json:"expression"` // ヘッダー名 or JSONPath 式
	Operator   CompareOp    `json:"operator"`   // eq, neq, gt, lt, gte, lte
	Expected   string       `json:"expected"`
}

// AssertTarget はアサーションの対象を表す
type AssertTarget string

const (
	TargetStatus   AssertTarget = "status"
	TargetHeader   AssertTarget = "header"
	TargetJSONPath AssertTarget = "jsonpath"
)

// CompareOp は比較演算子を表す
type CompareOp string

const (
	OpEq  CompareOp = "eq"
	OpNeq CompareOp = "neq"
	OpGt  CompareOp = "gt"
	OpLt  CompareOp = "lt"
	OpGte CompareOp = "gte"
	OpLte CompareOp = "lte"
)

// AssertionStatus はアサーションの実行結果を表す
type AssertionStatus string

const (
	AssertPass AssertionStatus = "pass"
	AssertFail AssertionStatus = "fail"
	AssertSkip AssertionStatus = "skip"
)
