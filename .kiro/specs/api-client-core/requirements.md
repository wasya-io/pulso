# Requirements Document

## Introduction

本ドキュメントは macOS ネイティブ API クライアントアプリケーションのコア機能に関する要件を定義する。Wails + Go + Svelte で構築し、チーム開発での利用を想定する。コレクションやリクエスト定義は JSON 形式で git 管理し、アプリ固有データ（履歴等）は SQLite に保存する。軽量・クラウド不要・高速レスポンスを設計方針とする。

## Glossary

- **Collection**: API リクエストをグループ化するためのツリー構造の単位。JSON ファイルとして永続化され、git で共有される
- **Folder**: Collection 内でリクエストやサブフォルダを階層的に整理するためのコンテナ
- **Request**: HTTP リクエストの定義。メソッド、URL、ヘッダー、ボディ、認証情報を含む
- **Environment**: 環境変数のセット。dev / staging / prod など複数の環境を切り替えて利用する
- **Variable**: キーと値のペア。Environment、Collection、Folder、Request の各スコープで定義可能。リクエストの URL やヘッダー内で参照される
- **Variable_Scope**: Variable が定義されるスコープの階層。優先度は Request > Folder > Collection > Environment の順（より狭いスコープが優先）
- **Secret_Variable**: git 管理対象外とすべき機密性の高い Variable（API キー、トークンなど）
- **Request_Engine**: Go バックエンドの HTTP クライアント実装。リクエスト送信とレスポンス受信を担う
- **Collection_Store**: Collection の CRUD と永続化を管理するサービス
- **Environment_Store**: Environment の管理と切り替えを担うサービス
- **History_Store**: リクエスト履歴の保存と検索を担うサービス（SQLite に保存）
- **Test_Runner**: レスポンスに対するテストアサーションを実行するサービス
- **Variable_Resolver**: リクエスト送信前に Variable プレースホルダを実際の値に解決するサービス
- **Collection_Runner**: フォルダ内のリクエストを順番に連続実行し、結果を集約するサービス
- **Pre_Request**: リクエスト送信前に自動実行される前処理リクエスト。認証トークン取得やテストデータ準備などに利用される

## Requirements

### Requirement 1: コレクション管理

**User Story:** チーム開発者として、API リクエストをコレクションとフォルダで階層的に整理したい。これにより、大量のリクエストを体系的に管理し、git を通じてチームで共有できる。

#### Acceptance Criteria

1. WHEN ユーザーが新規コレクションの作成を指示した場合、THE Collection_Store SHALL 一意な ID（UUID v4 形式）を持つ Collection を生成し、コレクション名（1〜128文字）を設定して JSON ファイルとして永続化する
2. WHEN ユーザーがコレクション内にフォルダの作成を指示した場合、THE Collection_Store SHALL 指定された親ノードの配下に Folder を作成し、永続化する
3. IF フォルダ作成時に指定された親ノード ID が存在しない場合、THEN THE Collection_Store SHALL 親ノードが見つからない旨のエラーメッセージを返し、コレクションの状態を変更しない
4. THE Collection_Store SHALL Collection のツリー構造を最大 50 階層の深さまでネスト可能にする
5. WHEN ユーザーがノードの並び替えを指示した場合、THE Collection_Store SHALL 同一階層内でのノードの順序を変更し、変更を永続化する
6. WHEN ユーザーがノードの移動を指示した場合、THE Collection_Store SHALL 異なる階層間でのノード移動を実行し、移動後にすべてのノードが単一の親を持ち、循環参照が存在しないことを保証する
7. THE Collection_Store SHALL Collection データを JSON 形式でファイルシステムに保存し、1コレクションにつき1ファイルの構造で保存することで git による差分管理を可能にする
8. IF Collection の JSON ファイルが不正な形式である場合、THEN THE Collection_Store SHALL パースエラーの内容と対象ファイルパスを含むエラーメッセージを返す
9. IF ノード移動により最大ネスト階層（50階層）を超過する場合、THEN THE Collection_Store SHALL 階層上限を超過する旨のエラーメッセージを返し、移動を実行しない

### Requirement 2: リクエスト定義と送信

**User Story:** 開発者として、HTTP リクエストを定義して API サーバーに送信したい。これにより、API の動作確認やデバッグを効率的に行える。

#### Acceptance Criteria

1. THE Request SHALL HTTP メソッド（GET, POST, PUT, PATCH, DELETE, HEAD, OPTIONS）を指定可能にする
2. THE Request SHALL URL（最大 2048 文字）、ヘッダー（最大 50 個）、クエリパラメータ（最大 50 個）、リクエストボディを定義可能にする
3. WHEN リクエストボディを定義する場合、THE Request SHALL JSON、フォームデータ（URL エンコード）、プレーンテキスト、バイナリの Content-Type を選択可能にする
4. WHEN ユーザーがリクエスト送信を指示した場合、THE Request_Engine SHALL 定義された HTTP リクエストを対象サーバーに送信し、レスポンスを返す
5. WHEN レスポンスを受信した場合、THE Request_Engine SHALL ステータスコード、レスポンスヘッダー、レスポンスボディ、応答時間（ミリ秒単位）を返す
6. IF リクエスト送信中にネットワークエラーが発生した場合、THEN THE Request_Engine SHALL エラーの種別（タイムアウト、DNS 解決失敗、接続拒否、TLS ハンドシェイク失敗）を含むエラー情報を返す
7. IF リクエスト送信中にタイムアウトが発生した場合、THEN THE Request_Engine SHALL 設定されたタイムアウト時間（デフォルト: 30000 ミリ秒、設定可能範囲: 1〜300000 ミリ秒）を超過した旨のエラーを返す
8. IF ユーザーが無効な URL（スキームが http/https 以外、またはホスト名が空）を指定してリクエスト送信を指示した場合、THEN THE Request_Engine SHALL リクエストを送信せず、URL が無効である旨のエラーを返す

### Requirement 3: 環境変数管理

**User Story:** 開発者として、複数の環境（dev / staging / prod）の変数を切り替えて利用したい。また、コレクション・フォルダ・リクエスト単位でも変数を定義し、同じ API でもフォルダごとに異なるパラメータで実行したい。これにより、同じリクエスト定義で異なる環境・条件に対して柔軟にテストできる。

#### Acceptance Criteria

1. THE Environment_Store SHALL Environment の作成・読み取り・更新・削除（CRUD）を可能にし、最大100件まで管理可能にする
2. WHEN ユーザーがアクティブな環境を切り替えた場合、THE Environment_Store SHALL 選択された Environment の Variable セットを有効にする
3. THE Variable SHALL キー名と値のペアとして定義され、キー名は英数字・アンダースコア・ハイフンのみで構成される1〜128文字の文字列とし、リクエスト URL、ヘッダー、ボディ内で `{{variable_name}}` 構文により参照可能にする
4. THE Variable SHALL Environment（グローバル）、Collection、Folder、Request の4つのスコープで定義可能にする
5. WHEN 同一キー名の Variable が複数のスコープで定義されている場合、THE Variable_Resolver SHALL Request > Folder > Collection > Environment の優先順位（狭いスコープ優先）で値を解決する
6. WHEN Folder が複数階層にネストされている場合、THE Variable_Resolver SHALL 子 Folder の Variable を親 Folder の Variable より優先して解決する
7. WHEN リクエスト送信前に Variable プレースホルダが検出された場合、THE Variable_Resolver SHALL スコープ優先順位に従ってプレースホルダを解決する
8. IF 全スコープを検索しても未定義の Variable が参照された場合、THEN THE Variable_Resolver SHALL 未解決の Variable 名を含むエラー情報を返し、リクエスト送信を中止する
9. IF アクティブな Environment が未選択の状態で、かつ下位スコープ（Collection / Folder / Request）にも該当 Variable が定義されていない場合、THEN THE Variable_Resolver SHALL 環境未選択かつ Variable 未定義を示すエラー情報を返し、リクエスト送信を中止する
10. THE Environment_Store SHALL Variable を通常の Variable と Secret_Variable に分類可能にする
11. THE Environment_Store SHALL Secret_Variable を JSON ファイルから除外し、アプリローカルの SQLite に保存する
12. THE Environment_Store SHALL 通常の Variable（全スコープ）を JSON ファイルに保存し、git による共有を可能にする
13. IF 既存の Environment と同一の名前で Environment を作成しようとした場合、THEN THE Environment_Store SHALL 名前重複を示すエラー情報を返し、作成を拒否する

### Requirement 4: 認証

**User Story:** 開発者として、認証が必要な API に対してリクエストを送信したい。これにより、保護されたエンドポイントの動作確認ができる。

#### Acceptance Criteria

1. WHEN Bearer Token 認証が選択された場合、THE Request_Engine SHALL `Authorization: Bearer <token>` ヘッダーをリクエストに付与する
2. WHEN Basic Auth 認証が選択された場合、THE Request_Engine SHALL ユーザー名とパスワードを `username:password` 形式で Base64 エンコードし、`Authorization: Basic <encoded>` ヘッダーをリクエストに付与する
3. THE Request SHALL 認証方式として「認証なし」「Bearer Token」「Basic Auth」のいずれかを選択可能にし、デフォルトは「認証なし」とする
4. WHEN 認証設定に Variable プレースホルダが含まれる場合、THE Variable_Resolver SHALL リクエスト送信前に認証トークンやクレデンシャルのプレースホルダを解決する
5. IF Bearer Token 認証が選択された状態でトークンが空である場合、THEN THE Request_Engine SHALL リクエストを送信せず、トークンが未入力であることを示すエラーメッセージを表示する
6. IF Basic Auth 認証が選択された状態でユーザー名またはパスワードが空である場合、THEN THE Request_Engine SHALL リクエストを送信せず、未入力フィールドを示すエラーメッセージを表示する
7. IF 認証設定内の Variable プレースホルダが解決できない場合、THEN THE Variable_Resolver SHALL リクエストを送信せず、未解決のプレースホルダ名を含むエラーメッセージを表示する

### Requirement 5: レスポンステスト

**User Story:** 開発者として、API レスポンスに対してアサーションを定義し自動検証したい。これにより、API の振る舞いが期待通りであることを継続的に確認できる。

#### Acceptance Criteria

1. THE Test_Runner SHALL レスポンスのステータスコードに対する等価アサーションを実行可能にする
2. THE Test_Runner SHALL レスポンスヘッダーの存在確認と値の等価アサーションを実行可能にする（ヘッダー名の照合は大文字・小文字を区別しない）
3. WHEN JSONPath 式が指定された場合、THE Test_Runner SHALL レスポンスボディから該当する値を抽出し、期待値との比較を実行する
4. THE Test_Runner SHALL 比較演算として等価（eq）、不等価（neq）、より大きい（gt）、より小さい（lt）、以上（gte）、以下（lte）を提供し、gt / lt / gte / lte 演算は両辺を数値として評価する
5. WHEN テストが実行された場合、THE Test_Runner SHALL 各アサーションの結果（成功 / 失敗 / スキップ）、失敗時の期待値と実際の値、および全アサーションの総合結果（全件成功で合格、1 件以上の失敗で不合格）を含むテスト結果を返す
6. IF JSONPath 式が不正な構文である場合、THEN THE Test_Runner SHALL 構文エラーの内容を含むエラー情報を返し、該当アサーションを失敗として記録する
7. IF レスポンスボディが JSON として解析不能な場合、THEN THE Test_Runner SHALL JSON パースエラーを返し、JSONPath ベースのアサーションをスキップとして記録する（ステータスコードおよびヘッダーに対するアサーションは引き続き実行する）
8. IF JSONPath 式が構文的に正しいが該当する値が存在しない場合、THEN THE Test_Runner SHALL パス不一致を示すエラー情報を返し、該当アサーションを失敗として記録する
9. IF gt / lt / gte / lte 演算の対象値が数値に変換不能な場合、THEN THE Test_Runner SHALL 型不一致を示すエラー情報を返し、該当アサーションを失敗として記録する

### Requirement 6: リクエスト履歴

**User Story:** 開発者として、過去のリクエストとレスポンスの詳細を確認したい。これにより、API の動作変化の追跡やデバッグが容易になる。

#### Acceptance Criteria

1. WHEN リクエストが送信されレスポンスが受信された場合、THE History_Store SHALL リクエスト（メソッド、URL、ヘッダー、ボディ）とレスポンス（ステータスコード、ヘッダー、ボディ、応答時間ミリ秒）をタイムスタンプ付きで保存する
2. WHEN テストアサーションがリクエストに対して実行された場合、THE History_Store SHALL 各アサーションの名称・合否ステータス・期待値・実測値を該当の履歴エントリに関連付けて保存する
3. THE History_Store SHALL 履歴一覧を時系列の降順（最新が先頭）で返却し、デフォルトの取得件数を50件とし、オフセットベースのページネーションで追加取得を可能にする
4. THE History_Store SHALL 履歴一覧の各エントリについて、メソッド、URL、ステータスコード、応答時間、タイムスタンプ、テスト合否サマリー（合格数/総数）をサマリー情報として返却する
5. THE History_Store SHALL 履歴データを SQLite に保存し、保持上限を10,000件とし、上限超過時は最も古いエントリから自動的に削除する
6. WHEN ユーザーが履歴エントリを選択した場合、THE History_Store SHALL リクエストとレスポンスの完全な詳細（ヘッダー、ボディ、テスト結果を含む）を取得して返す
7. IF 存在しない履歴エントリが選択された場合、THEN THE History_Store SHALL エントリが見つからない旨を示すエラーを返し、履歴一覧の表示状態を維持する

### Requirement 7: データ永続化

**User Story:** 開発者として、アプリのデータが適切に分離・保存されることを期待する。これにより、チーム共有データと個人データが明確に区別され、git での協業が円滑になる。

#### Acceptance Criteria

1. THE Collection_Store SHALL コレクションと環境変数（Secret_Variable を除く）のデータをプロジェクトディレクトリ内の JSON ファイルに保存する
2. THE History_Store SHALL 履歴データを `~/Library/Application Support/api-client/` 配下の SQLite データベースに保存する
3. THE Environment_Store SHALL Secret_Variable を `~/Library/Application Support/api-client/` 配下の SQLite データベースに保存する
4. IF SQLite データベースファイルが存在しない状態でアプリケーションが起動した場合、THEN THE History_Store SHALL データベースファイルとスキーマを `~/Library/Application Support/api-client/` 配下に自動作成する
5. IF SQLite データベースファイルが既に存在する状態でアプリケーションが起動した場合、THEN THE History_Store SHALL 既存データを保持したまま、必要なスキーママイグレーションのみを適用する
6. IF SQLite データベースへの接続またはスキーマ作成が失敗した場合、THEN THE History_Store SHALL 失敗原因（ファイル権限、ディスク容量、パスの不正など）を含むエラーを返し、アプリケーションの起動を中止する
7. IF JSON ファイルへの書き込みが失敗した場合、THEN THE Collection_Store SHALL 失敗原因とファイルパスを含むエラーを返し、書き込み前のデータ状態を維持する

### Requirement 8: Variable 解決（パーサーとプリティプリンター）

**User Story:** 開発者として、リクエスト内の `{{variable}}` プレースホルダが正確に解析・解決されることを期待する。これにより、環境に依存しないリクエスト定義が可能になる。

#### Acceptance Criteria

1. WHEN テキスト内に `{{variable_name}}` パターンが含まれる場合、THE Variable_Resolver SHALL パターンを認識し、Variable 名を抽出する。Variable 名は英数字、アンダースコア、ハイフンのみで構成され、1文字以上128文字以下とする
2. THE Variable_Resolver SHALL 単一テキスト内の複数の Variable プレースホルダ（最大64個まで）を全て左から右の順序で解決する
3. THE Variable_Resolver SHALL ネストされたプレースホルダ（`{{prefix_{{env}}}}`）を内側から順に解決する。ネストの最大深度は5階層とする
4. WHEN 全ての Variable が正常に解決された場合、THE Variable_Resolver SHALL 未解決プレースホルダを含まない完全なテキストを出力する（プリティプリンター）
5. THE Variable_Resolver SHALL 解決済みテキストを再度パースした場合に元のテンプレート構造と同等の Variable 参照を復元できるラウンドトリップ特性を維持する
6. IF `{{` で始まるが `}}` で閉じられていないパターンが検出された場合、THEN THE Variable_Resolver SHALL エラーを返す。エラーには入力テキスト先頭からの文字オフセット位置を含める
7. IF 参照された Variable 名に対応する定義が存在しない場合、THEN THE Variable_Resolver SHALL 未定義 Variable 名を示すエラーを返し、該当プレースホルダを未解決のまま保持する
8. IF Variable の解決過程で循環参照（A→B→A）が検出された場合、THEN THE Variable_Resolver SHALL 循環参照に関与する Variable 名のリストを含むエラーを返し、解決処理を中断する

### Requirement 9: フォルダ内リクエストの連続実行（コレクションランナー）

**User Story:** 開発者として、フォルダ内の複数リクエストを順番に連続実行したい。これにより、API のワークフロー全体（例: ユーザー作成 → ログイン → データ取得）を一括でテストできる。

#### Acceptance Criteria

1. WHEN ユーザーがフォルダに対して連続実行を指示した場合、THE Collection_Runner SHALL フォルダ内の全リクエスト（最大500件）をツリー表示順に上から下へ順番に実行する
2. WHILE Collection_Runner が連続実行中である場合、THE Collection_Runner SHALL 各リクエストの完了直後にそのリクエストの実行結果（ステータスコード、応答時間ミリ秒、テスト合否）を表示する
3. WHEN 全リクエストの実行が完了した場合、THE Collection_Runner SHALL 合計実行数、成功数、失敗数、スキップ数、合計応答時間（ミリ秒）のサマリーを表示する
4. IF 実行中にリクエストが失敗（ネットワークエラーまたはテスト不合格）した場合、THEN THE Collection_Runner SHALL 該当リクエストを失敗として記録し、後続のリクエストの実行を継続する（デフォルト動作）
5. IF エラー時停止オプションが有効な状態でリクエストが失敗した場合、THEN THE Collection_Runner SHALL 後続のリクエストの実行を停止し、未実行のリクエストをスキップとして記録し、その時点までの結果サマリーを表示する
6. IF 対象フォルダにサブフォルダが含まれる場合、THEN THE Collection_Runner SHALL サブフォルダ内のリクエストもツリー表示順に再帰的に実行する
7. WHEN ユーザーが実行中にキャンセルを指示した場合、THE Collection_Runner SHALL 現在実行中のリクエストの完了（リクエスト自体のタイムアウト設定に従う）を待って実行を停止し、それまでの実行結果を保持してサマリーを表示する
8. WHEN Collection_Runner が各リクエストを実行する場合、THE Collection_Runner SHALL Variable_Resolver によるプレースホルダ解決と認証設定の適用を行った上でリクエストを送信する
9. IF 個別リクエスト実行時に Variable_Resolver によるプレースホルダ解決が失敗した場合、THEN THE Collection_Runner SHALL 該当リクエストをスキップとして記録し、未解決の Variable 名を結果に含め、後続のリクエストの実行を継続する
10. IF 対象フォルダ内にリクエストが1件も存在しない場合、THEN THE Collection_Runner SHALL 実行対象なしを示す情報を返し、実行を開始しない

### Requirement 10: プリリクエスト（前処理リクエスト）

**User Story:** 開発者として、あるリクエストの送信前に別のリクエストを自動実行したい。これにより、認証トークンの取得やテストデータの準備など、前提条件を自動化できる。

#### Acceptance Criteria

1. THE Request SHALL プリリクエストとして他のリクエストへの参照を定義可能にする
2. THE Request SHALL 最大20件のプリリクエストを定義可能にし、定義された順序で逐次実行する
3. THE Request SHALL 同一コレクション内だけでなく、異なるコレクションやフォルダからもプリリクエストを参照可能にする
4. WHEN リクエスト送信が指示された場合、THE Request_Engine SHALL プリリクエストを定義順に全て実行した後に、本体リクエストを送信する。プリリクエスト自身にもプリリクエストが定義されている場合、再帰的に解決し、最大ネスト深度は10階層とする
5. IF プリリクエストの実行中にエラー（ネットワークエラーまたはテスト不合格）が発生した場合、THEN THE Request_Engine SHALL 本体リクエストの送信を中止し、どのプリリクエストで失敗したかを含むエラーを返す
6. WHEN プリリクエストのレスポンスが受信された場合、THE Request_Engine SHALL レスポンスボディから JSONPath 式で値を抽出し、後続のリクエスト（他のプリリクエストや本体リクエスト）の Variable として利用可能にする。抽出された Variable は Variable_Scope において Request スコープと同等の優先度で適用される
7. IF プリリクエストの参照先が存在しない（削除済み）場合、THEN THE Request_Engine SHALL 参照先が見つからない旨のエラーを返し、実行を中止する
8. IF プリリクエストの定義に循環参照（A→B→A）が存在する場合、THEN THE Request_Engine SHALL 実行開始前に循環参照を検出してエラーを返し、実行を中止する
9. IF プリリクエストの再帰的なネスト深度が10階層を超過する場合、THEN THE Request_Engine SHALL ネスト深度上限を超過した旨のエラーを返し、実行を中止する

### Requirement 11: 変数名の入力補完

**User Story:** 開発者として、URL やリクエストボディの入力フィールドで `{{` を入力した際に、定義済みの変数名が補完候補として表示されてほしい。これにより、変数名の入力ミスを防ぎ、利用可能な変数をすぐに確認できる。

#### Acceptance Criteria

1. WHEN ユーザーが入力フィールドで `{{` を入力した場合、THE UI SHALL 現在のリクエストに適用される全スコープ（Environment、Collection、Folder、Request）の Variable 名を補完候補リストとして最大50件まで表示する
2. THE UI SHALL 補完候補の各 Variable についてスコープの出自（Environment、Collection、Folder、Request のいずれか）をラベルとして表示する
3. WHEN 同一キー名の Variable が複数スコープに存在する場合、THE UI SHALL 各スコープの定義をそれぞれ個別の候補として表示し、優先適用されるスコープ（Request > Folder > Collection > Environment）を識別可能にする
4. WHEN ユーザーが `{{` に続けて文字を入力した場合、THE UI SHALL 入力中の文字列を Variable 名に対して前方一致（大文字・小文字を区別しない）でフィルタリングし、一致する候補のみを表示する
5. WHEN ユーザーが補完候補を選択した場合、THE UI SHALL トリガーとなった `{{` および入力済みのフィルタ文字列を `{{variable_name}}` の形式で置換し、カーソルを閉じ括弧 `}}` の直後に配置する
6. IF 補完候補リスト表示中にユーザーが Escape キーを押下した場合、または入力フィールドからフォーカスが外れた場合、または `{{` を削除した場合、THEN THE UI SHALL 補完候補リストを閉じ、入力中のテキストをそのまま保持する
7. IF 現在のスコープに Variable が1件も定義されていない場合、THEN THE UI SHALL 補完候補リストを表示せず、`{{` の入力をそのまま通常テキストとして扱う
8. THE UI SHALL URL、ヘッダー値、クエリパラメータ値、リクエストボディ、認証設定の各入力フィールドで補完を提供する
9. THE UI SHALL 補完候補リストの表示を100ミリ秒以内に開始する

### Requirement 12: レスポンス値の変数抽出

**User Story:** 開発者として、API レスポンスのボディから値を抽出し環境変数にセットしたい。これにより、認証トークンやリソース ID など、後続のリクエストで必要な動的な値を自動的に引き渡せる。

#### Acceptance Criteria

1. THE Request SHALL レスポンスボディからの値抽出ルールを定義可能にする。ルールは JSONPath 式、格納先の Variable 名、保存先スコープ（Environment / Collection / Folder / Request）、および永続性（一時変数または永続変数）のセットで構成される
2. THE Request SHALL 最大20件の抽出ルールを定義可能にし、定義された順序で上から順に実行する
3. WHEN レスポンスを受信した場合、THE Request_Engine SHALL 定義された抽出ルールを定義順に実行し、JSONPath 式でレスポンスボディから値を抽出する。抽出された値がスカラー（文字列・数値・真偽値・null）の場合は文字列に変換して Variable にセットし、配列またはオブジェクトの場合は JSON 文字列に変換して Variable にセットする
4. THE Request_Engine SHALL 抽出した Variable を指定されたスコープに保存する。一時変数として指定された場合はアプリケーション起動から終了までの間のみ有効とし、永続変数として指定された場合は JSON ファイルまたは SQLite に永続化する。保存先スコープのデフォルトは Request スコープ、永続性のデフォルトは一時変数とする
5. IF JSONPath 式の構文が不正である場合、THEN THE Request_Engine SHALL 該当の抽出ルールをスキップし、構文エラーの内容と該当ルールの JSONPath 式を結果に含め、後続の抽出ルールの実行を継続する
6. IF レスポンスボディが JSON として解析不能な場合、THEN THE Request_Engine SHALL 全ての抽出ルールの実行をスキップし、JSON パースエラーを結果に含める
7. IF JSONPath 式に該当する値が存在しない場合、THEN THE Request_Engine SHALL 該当の抽出ルールをスキップし、パス不一致のエラー情報を結果に含め、該当 Variable を未セット状態のまま保持する（既存の同名 Variable が存在する場合はその値を変更しない）
8. THE Request_Engine SHALL 抽出処理の結果として、各ルールごとの実行ステータス（成功 / スキップ）、成功時は抽出した値と保存先スコープ、スキップ時はエラー理由をレスポンス表示に含める

### Requirement 13: curl コマンド生成

**User Story:** 開発者として、定義したリクエストを curl コマンドとしてエクスポートしたい。これにより、チームメンバーへの共有やスクリプトへの組み込み、ターミナルでの再実行が容易になる。

#### Acceptance Criteria

1. WHEN ユーザーが curl コマンド生成を指示した場合、THE Request_Engine SHALL 現在のリクエスト定義から macOS の zsh ターミナルでそのまま実行可能な curl コマンド文字列を生成する
2. WHEN curl コマンド生成を実行する場合、THE Request_Engine SHALL Variable_Resolver を使用して全ての `{{variable}}` プレースホルダをスコープ優先順位に従い解決し、解決済みの値を curl コマンドに埋め込む
3. THE Request_Engine SHALL HTTP メソッド（GET 以外の場合に -X フラグで指定）、URL（クエリパラメータを含む）、ヘッダー（各ヘッダーを個別の -H フラグで指定）、リクエストボディ（JSON・フォームデータ・プレーンテキストの場合は -d フラグ、バイナリの場合は --data-binary フラグ）、認証ヘッダー（-H フラグ）を含む curl コマンドを生成する
4. THE Request_Engine SHALL curl コマンド内の全ての引数値をシングルクォートで囲み、値にシングルクォートが含まれる場合は `'\''` パターン（シングルクォート終了・エスケープ済みシングルクォート・シングルクォート開始）でエスケープする
5. WHEN curl コマンドが生成された場合、THE Request_Engine SHALL 生成されたコマンド文字列をユーザーに表示し、クリップボードへのコピー操作を提供する
6. IF Variable プレースホルダが解決できない場合、THEN THE Request_Engine SHALL 未解決のプレースホルダ名を全て列挙したエラー情報を表示し、curl コマンドの生成を中止する
7. IF リクエスト定義に URL が設定されていない場合、THEN THE Request_Engine SHALL URL 未設定を示すエラー情報を表示し、curl コマンドの生成を中止する
