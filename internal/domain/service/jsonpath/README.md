# JSONPath サブセット実装

RFC 9535 の必要最小限のサブセットを実装した JSONPath エンジン。

## サポートする機能

### パス記法

- **ドット記法**: `$.field.nested`
- **ブラケット記法**: `$['field']`, `$["field"]`, `$[0]`
- **配列インデックス**: `$[0]`, `$[1]`, `$[2]`
- **ワイルドカード**: `$.*`, `$[*]`, `$.users[*].name`

### 使用例

```go
import "api-client/internal/domain/service/jsonpath"

jp := jsonpath.New()

// JSON データから値を抽出
data := map[string]any{
    "user": map[string]any{
        "name": "Alice",
        "age": 30,
    },
}

// 単一値の抽出
result, err := jp.ExtractSingle("$.user.name", data)
// result: "Alice"

// 複数値の抽出（ワイルドカード使用時）
results, err := jp.Extract("$.users[*].name", data)
// results: []any{"Alice", "Bob", "Charlie"}

// JSON 文字列から直接抽出
jsonStr := `{"user": {"name": "Alice"}}`
results, err := jp.ExtractFromJSON("$.user.name", jsonStr)
```

## エラーハンドリング

### 構文エラー (`ErrJSONPathSyntax`)

- 空のパス
- 未閉じのブラケット `$[0`
- ドット後の空フィールド `$.user.`
- 負のインデックス `$[-1]`
- 無効なブラケット内容 `$[abc]`

### パス不一致 (`ErrJSONPathNotFound`)

- 存在しないフィールド
- 範囲外の配列インデックス
- 型の不一致（オブジェクトに対する配列インデックスなど）

**注意**: ワイルドカードを含むパスの場合、結果が空でもエラーは返されません。

## 制限事項

- 負のインデックス（配列末尾からのアクセス）はサポートしていません
- フィルタ式 `$[?(@.price < 10)]` はサポートしていません
- スライス記法 `$[0:5]` はサポートしていません
- 再帰的降下 `$..field` はサポートしていません

これらの機能は本プロジェクトの要件では不要なため実装していません。
