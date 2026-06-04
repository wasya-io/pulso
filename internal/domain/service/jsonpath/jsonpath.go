package jsonpath

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"api-client/internal/domain/model"
)

// JSONPath は JSON データから値を抽出するエンジン
type JSONPath struct{}

// New は新しい JSONPath エンジンを生成する
func New() *JSONPath {
	return &JSONPath{}
}

// PathSegment はパースされたパスの各セグメント
type PathSegment struct {
	Type  SegmentType // セグメントの種別
	Value string      // フィールド名またはインデックス
}

// SegmentType はセグメントの種別
type SegmentType string

const (
	SegmentTypeRoot      SegmentType = "root"      // $ ルート
	SegmentTypeField     SegmentType = "field"     // フィールド名
	SegmentTypeIndex     SegmentType = "index"     // 配列インデックス
	SegmentTypeWildcard  SegmentType = "wildcard"  // ワイルドカード *
)

// Extract は JSONPath 式に基づいて JSON データから値を抽出する
func (jp *JSONPath) Extract(path string, data any) ([]any, error) {
	// パスをパース
	segments, err := jp.Parse(path)
	if err != nil {
		return nil, err
	}

	// セグメントが空の場合はルートを返す
	if len(segments) == 0 {
		return []any{data}, nil
	}

	// ルートセグメントをスキップ（$ は常に最初）
	if len(segments) > 0 && segments[0].Type == SegmentTypeRoot {
		segments = segments[1:]
	}

	// セグメントが空になった場合はルートを返す
	if len(segments) == 0 {
		return []any{data}, nil
	}

	// 再帰的に値を抽出
	results := jp.extractRecursive(segments, []any{data})
	
	// ワイルドカードを含むパスの場合、結果が空でもエラーではない
	hasWildcard := false
	for _, seg := range segments {
		if seg.Type == SegmentTypeWildcard {
			hasWildcard = true
			break
		}
	}
	
	if len(results) == 0 && !hasWildcard {
		return nil, model.NewAppError(
			model.ErrJSONPathNotFound,
			"path not found in data",
			map[string]any{"path": path},
		)
	}

	return results, nil
}

// Parse は JSONPath 式を解析してセグメントのリストに変換する
func (jp *JSONPath) Parse(path string) ([]PathSegment, error) {
	if path == "" {
		return nil, model.NewAppError(
			model.ErrJSONPathSyntax,
			"empty path",
			nil,
		)
	}

	segments := []PathSegment{}
	current := path
	pos := 0

	// $ で始まる場合、ルートセグメントを追加
	if strings.HasPrefix(current, "$") {
		segments = append(segments, PathSegment{Type: SegmentTypeRoot, Value: "$"})
		current = current[1:]
		pos++
	}

	for len(current) > 0 {
		// ドット記法: .field
		if strings.HasPrefix(current, ".") {
			current = current[1:]
			pos++

			if len(current) == 0 {
				return nil, model.NewAppError(
					model.ErrJSONPathSyntax,
					"unexpected end after dot",
					map[string]any{"offset": pos},
				)
			}

			// ワイルドカード
			if strings.HasPrefix(current, "*") {
				segments = append(segments, PathSegment{Type: SegmentTypeWildcard, Value: "*"})
				current = current[1:]
				pos++
				continue
			}

			// フィールド名を抽出
			fieldName := ""
			i := 0
			for i < len(current) {
				ch := current[i]
				// フィールド名の終端: . または [
				if ch == '.' || ch == '[' {
					break
				}
				fieldName += string(ch)
				i++
			}

			if fieldName == "" {
				return nil, model.NewAppError(
					model.ErrJSONPathSyntax,
					"empty field name",
					map[string]any{"offset": pos},
				)
			}

			segments = append(segments, PathSegment{Type: SegmentTypeField, Value: fieldName})
			current = current[i:]
			pos += i
			continue
		}

		// ブラケット記法: ['field'] または ["field"] または [index] または [*]
		if strings.HasPrefix(current, "[") {
			closeIdx := strings.Index(current, "]")
			if closeIdx == -1 {
				return nil, model.NewAppError(
					model.ErrJSONPathSyntax,
					"unclosed bracket",
					map[string]any{"offset": pos},
				)
			}

			bracketContent := current[1:closeIdx]

			// ワイルドカード
			if bracketContent == "*" {
				segments = append(segments, PathSegment{Type: SegmentTypeWildcard, Value: "*"})
				current = current[closeIdx+1:]
				pos += closeIdx + 1
				continue
			}

			// シングルクォートまたはダブルクォートで囲まれたフィールド名
			if (strings.HasPrefix(bracketContent, "'") && strings.HasSuffix(bracketContent, "'")) ||
				(strings.HasPrefix(bracketContent, "\"") && strings.HasSuffix(bracketContent, "\"")) {
				fieldName := bracketContent[1 : len(bracketContent)-1]
				if fieldName == "" {
					return nil, model.NewAppError(
						model.ErrJSONPathSyntax,
						"empty field name in bracket notation",
						map[string]any{"offset": pos},
					)
				}
				segments = append(segments, PathSegment{Type: SegmentTypeField, Value: fieldName})
				current = current[closeIdx+1:]
				pos += closeIdx + 1
				continue
			}

			// 配列インデックス（数値）
			index, err := strconv.Atoi(bracketContent)
			if err != nil {
				return nil, model.NewAppError(
					model.ErrJSONPathSyntax,
					fmt.Sprintf("invalid bracket content: %s", bracketContent),
					map[string]any{"offset": pos, "content": bracketContent},
				)
			}
			if index < 0 {
				return nil, model.NewAppError(
					model.ErrJSONPathSyntax,
					"negative array index not supported",
					map[string]any{"offset": pos, "index": index},
				)
			}

			segments = append(segments, PathSegment{Type: SegmentTypeIndex, Value: strconv.Itoa(index)})
			current = current[closeIdx+1:]
			pos += closeIdx + 1
			continue
		}

		// 予期しない文字
		return nil, model.NewAppError(
			model.ErrJSONPathSyntax,
			fmt.Sprintf("unexpected character: %c", current[0]),
			map[string]any{"offset": pos, "char": string(current[0])},
		)
	}

	return segments, nil
}

// extractRecursive はセグメントのリストに基づいて再帰的に値を抽出する
func (jp *JSONPath) extractRecursive(segments []PathSegment, currentValues []any) []any {
	if len(segments) == 0 {
		return currentValues
	}

	segment := segments[0]
	remainingSegments := segments[1:]
	nextValues := []any{}

	for _, value := range currentValues {
		switch segment.Type {
		case SegmentTypeField:
			// オブジェクトからフィールドを抽出
			if obj, ok := value.(map[string]any); ok {
				if fieldValue, exists := obj[segment.Value]; exists {
					nextValues = append(nextValues, fieldValue)
				}
			}

		case SegmentTypeIndex:
			// 配列からインデックスを抽出
			index, _ := strconv.Atoi(segment.Value)
			if arr, ok := value.([]any); ok {
				if index >= 0 && index < len(arr) {
					nextValues = append(nextValues, arr[index])
				}
			}

		case SegmentTypeWildcard:
			// ワイルドカード: オブジェクトの全フィールドまたは配列の全要素
			if obj, ok := value.(map[string]any); ok {
				// オブジェクトの全フィールド
				for _, fieldValue := range obj {
					nextValues = append(nextValues, fieldValue)
				}
			} else if arr, ok := value.([]any); ok {
				// 配列の全要素
				nextValues = append(nextValues, arr...)
			}
		}
	}

	return jp.extractRecursive(remainingSegments, nextValues)
}

// ExtractSingle は単一の値を抽出する（複数結果がある場合は最初の値を返す）
func (jp *JSONPath) ExtractSingle(path string, data any) (any, error) {
	results, err := jp.Extract(path, data)
	if err != nil {
		return nil, err
	}

	if len(results) == 0 {
		return nil, model.NewAppError(
			model.ErrJSONPathNotFound,
			"path not found in data",
			map[string]any{"path": path},
		)
	}

	return results[0], nil
}

// ExtractFromJSON は JSON 文字列から値を抽出する
func (jp *JSONPath) ExtractFromJSON(path string, jsonData string) ([]any, error) {
	var data any
	if err := json.Unmarshal([]byte(jsonData), &data); err != nil {
		return nil, model.NewAppError(
			model.ErrJSONParse,
			"failed to parse JSON",
			map[string]any{"error": err.Error()},
		)
	}

	return jp.Extract(path, data)
}
