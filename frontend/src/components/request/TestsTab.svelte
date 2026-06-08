<script>
  /**
   * TestsTab - テストアサーション定義タブ
   *
   * リクエストに対するアサーション（テスト）ルールを定義する。
   * Assertion.name フィールドをコメント（任意）として使用する。
   */

  export let tests = [];   // Assertion[]
  export let loading = false;
  export let onChange = (tests) => {};

  // ターゲットの選択肢
  const targetOptions = [
    { value: 'status',   label: 'Status' },
    { value: 'header',   label: 'Header' },
    { value: 'jsonpath', label: 'JSONPath' },
  ];

  // 演算子の選択肢（全ターゲット共通）
  const operatorOptions = [
    { value: 'eq',  label: '= equals' },
    { value: 'neq', label: '≠ not equals' },
    { value: 'gt',  label: '> greater than' },
    { value: 'gte', label: '≥ greater or equal' },
    { value: 'lt',  label: '< less than' },
    { value: 'lte', label: '≤ less or equal' },
  ];

  // target ごとの expression プレースホルダー
  const expressionPlaceholder = {
    status:   '',
    header:   'Content-Type',
    jsonpath: '$.data.id',
  };

  // target ごとの expected プレースホルダー
  const expectedPlaceholder = {
    status:   '例: 200',
    header:   '例: application/json',
    jsonpath: '例: expected value',
  };

  function newAssertion() {
    return { name: '', target: 'status', expression: '', operator: 'eq', expected: '' };
  }

  function addAssertion() {
    tests = [...tests, newAssertion()];
    onChange(tests);
  }

  function removeAssertion(index) {
    tests = tests.filter((_, i) => i !== index);
    onChange(tests);
  }

  // target を変更したとき expression をリセット
  function handleTargetChange(index) {
    tests[index].expression = '';
    tests = tests; // Svelte に変更を通知
    onChange(tests);
  }

  // フィールド変更後に親へ通知（bind:value で値は既に更新済み）
  function notifyChange() {
    onChange([...tests]);
  }
</script>

<div class="tests-tab">
  <div class="tab-header">
    <h3>Tests</h3>
    <p class="description">レスポンスに対するアサーションを定義します。リクエスト送信後に自動で実行されます。</p>
  </div>

  <div class="tests-content">
    {#if tests.length === 0}
      <div class="empty-state">
        <p class="empty-text">アサーションがありません</p>
        <p class="empty-hint">「+ Add Assertion」ボタンでテストを追加できます。</p>
      </div>
    {:else}
      <div class="assertion-list">
        {#each tests as _, index}
          <div class="assertion-row" class:disabled={loading} class:invalid={tests[index].expected.trim() === ''}>
            <!-- 1行目: target / expression / operator / expected / 削除ボタン -->
            <div class="assertion-main">
              <!-- Target -->
              <select
                class="select target-select"
                bind:value={tests[index].target}
                disabled={loading}
                on:change={() => handleTargetChange(index)}
              >
                {#each targetOptions as opt}
                  <option value={opt.value}>{opt.label}</option>
                {/each}
              </select>

              <!-- Expression (header名 or JSONPath) — status の場合は非表示 -->
              {#if tests[index].target !== 'status'}
                <input
                  type="text"
                  class="input expression-input"
                  bind:value={tests[index].expression}
                  placeholder={expressionPlaceholder[tests[index].target]}
                  disabled={loading}
                  on:input={notifyChange}
                />
              {/if}

              <!-- Operator -->
              <select
                class="select operator-select"
                bind:value={tests[index].operator}
                disabled={loading}
                on:change={notifyChange}
              >
                {#each operatorOptions as opt}
                  <option value={opt.value}>{opt.label}</option>
                {/each}
              </select>

              <!-- Expected -->
              <input
                type="text"
                class="input expected-input"
                class:empty-warning={tests[index].expected.trim() === ''}
                bind:value={tests[index].expected}
                placeholder={expectedPlaceholder[tests[index].target]}
                disabled={loading}
                on:input={notifyChange}
              />

              <!-- 削除ボタン -->
              <button
                class="remove-btn"
                title="削除"
                disabled={loading}
                on:click={() => removeAssertion(index)}
              >
                ✕
              </button>
            </div>

            <!-- 2行目: コメント（任意） / expected 未入力の警告 -->
            <div class="assertion-comment">
              {#if tests[index].expected.trim() === ''}
                <span class="skip-notice">⚠ Expected が空のためこのテストはスキップされます</span>
              {:else}
                <input
                  type="text"
                  class="input comment-input"
                  bind:value={tests[index].name}
                  placeholder="Comment (optional) — このテストの意図や備考"
                  disabled={loading}
                  on:input={notifyChange}
                />
              {/if}
            </div>
          </div>
        {/each}
      </div>
    {/if}

    <div class="add-row">
      <button class="add-btn" disabled={loading} on:click={addAssertion}>
        + Add Assertion
      </button>
    </div>
  </div>
</div>

<style>
  .tests-tab {
    display: flex;
    flex-direction: column;
    height: 100%;
    background: #1e1e1e;
  }

  .tab-header {
    padding: 1rem;
    border-bottom: 1px solid #3a3a3a;
  }

  .tab-header h3 {
    margin: 0 0 0.25rem 0;
    font-size: 1rem;
    font-weight: 600;
    color: #e0e0e0;
  }

  .tab-header .description {
    margin: 0;
    font-size: 0.8125rem;
    color: #888;
    line-height: 1.4;
  }

  .tests-content {
    flex: 1;
    overflow-y: auto;
    padding: 0.75rem 1rem;
    display: flex;
    flex-direction: column;
    gap: 0.5rem;
  }

  /* 空状態 */
  .empty-state {
    padding: 2rem 0;
    text-align: center;
  }

  .empty-text {
    margin: 0 0 0.25rem 0;
    font-size: 0.875rem;
    color: #888;
    font-weight: 500;
  }

  .empty-hint {
    margin: 0;
    font-size: 0.8125rem;
    color: #666;
  }

  /* アサーション一覧 */
  .assertion-list {
    display: flex;
    flex-direction: column;
    gap: 0.375rem;
  }

  .assertion-row {
    border: 1px solid #3a3a3a;
    border-radius: 6px;
    overflow: hidden;
    background: #252525;
    transition: border-color 0.15s;
  }

  .assertion-row:not(.disabled):hover {
    border-color: #555;
  }

  .assertion-row.disabled {
    opacity: 0.6;
  }

  /* 1行目 */
  .assertion-main {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    padding: 0.5rem 0.625rem;
  }

  /* 2行目 */
  .assertion-comment {
    border-top: 1px solid #333;
    padding: 0.375rem 0.625rem;
    background: #1e1e1e;
  }

  /* 共通入力スタイル */
  .input,
  .select {
    padding: 0.375rem 0.5rem;
    border: 1px solid #3a3a3a;
    border-radius: 4px;
    background: #2a2a2a;
    color: #e0e0e0;
    font-size: 0.8125rem;
    font-family: inherit;
    outline: none;
    transition: border-color 0.15s;
  }

  .input:focus,
  .select:focus {
    border-color: #6366f1;
  }

  .input:disabled,
  .select:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  /* Target セレクト */
  .target-select {
    width: 90px;
    flex-shrink: 0;
    cursor: pointer;
  }

  /* Operator セレクト */
  .operator-select {
    width: 130px;
    flex-shrink: 0;
    cursor: pointer;
  }

  /* Expression 入力（header / jsonpath のとき表示） */
  .expression-input {
    flex: 1;
    min-width: 80px;
  }

  /* Expected 入力 */
  .expected-input {
    flex: 1;
    min-width: 80px;
  }

  /* コメント入力 */
  .comment-input {
    width: 100%;
    box-sizing: border-box;
    background: transparent;
    border-color: transparent;
    color: #888;
    font-size: 0.75rem;
    font-style: italic;
  }

  .comment-input:focus {
    border-color: #6366f1;
    color: #ccc;
    background: #2a2a2a;
    font-style: normal;
  }

  .comment-input::placeholder {
    color: #555;
    font-style: italic;
  }

  /* expected 空のとき警告スタイル */
  .assertion-row.invalid {
    border-color: #92400e;
    background: #1e1a14;
  }

  .input.empty-warning {
    border-color: #92400e;
    background: rgba(146, 64, 14, 0.1);
  }

  .skip-notice {
    display: block;
    padding: 0 0.125rem;
    font-size: 0.75rem;
    color: #f59e0b;
    font-style: italic;
  }

  /* 削除ボタン */
  .remove-btn {
    flex-shrink: 0;
    width: 24px;
    height: 24px;
    display: flex;
    align-items: center;
    justify-content: center;
    border: none;
    border-radius: 4px;
    background: transparent;
    color: #666;
    font-size: 0.75rem;
    cursor: pointer;
    transition: background 0.15s, color 0.15s;
    padding: 0;
  }

  .remove-btn:hover:not(:disabled) {
    background: rgba(239, 68, 68, 0.15);
    color: #f87171;
  }

  .remove-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  /* Add ボタン行 */
  .add-row {
    padding-top: 0.25rem;
  }

  .add-btn {
    padding: 0.5rem 1rem;
    border: 1px dashed #444;
    border-radius: 6px;
    background: transparent;
    color: #888;
    font-size: 0.8125rem;
    font-family: inherit;
    cursor: pointer;
    width: 100%;
    text-align: center;
    transition: border-color 0.15s, color 0.15s, background 0.15s;
  }

  .add-btn:hover:not(:disabled) {
    border-color: #6366f1;
    color: #6366f1;
    background: rgba(99, 102, 241, 0.05);
  }

  .add-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  /* スクロールバー */
  .tests-content::-webkit-scrollbar {
    width: 6px;
  }

  .tests-content::-webkit-scrollbar-track {
    background: #1e1e1e;
  }

  .tests-content::-webkit-scrollbar-thumb {
    background: #3a3a3a;
    border-radius: 3px;
  }

  .tests-content::-webkit-scrollbar-thumb:hover {
    background: #4a4a4a;
  }
</style>
