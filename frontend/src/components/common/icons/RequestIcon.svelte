<script>
  // selected: true のとき微笑み、false のとき目を閉じている
  export let selected = false;
  export let size = 16;
</script>

<svg
  width={size}
  height={size}
  viewBox="0 0 16 16"
  fill="none"
  xmlns="http://www.w3.org/2000/svg"
  aria-hidden="true"
>
  <!-- ページ本体 -->
  <rect x="2" y="1" width="10" height="14" rx="1.5" fill="currentColor" opacity="0.9" />
  <!-- 折り返し（ドッグイヤー） -->
  <path
    d="M9 1 L12 4 L9 4 Z"
    fill="currentColor"
    opacity="0.5"
  />
  <path
    d="M9 1 L12 4 H9 Z"
    fill="white"
    opacity="0.25"
  />

  <!-- 顔：選択中（微笑み） -->
  {#if selected}
    <!-- 目（左・丸く開いた） -->
    <circle cx="5.8" cy="8.5" r="0.85" fill="white" />
    <!-- 目（右・丸く開いた） -->
    <circle cx="8.8" cy="8.5" r="0.85" fill="white" />
    <!-- 口（スマイル） -->
    <path
      d="M5.4 10.5 Q7.3 11.8 9.2 10.5"
      stroke="white"
      stroke-width="0.75"
      stroke-linecap="round"
      fill="none"
    />
  {:else}
    <!-- 目（左・閉じた弧） -->
    <path
      d="M5.1 8.5 Q5.8 7.8 6.5 8.5"
      stroke="white"
      stroke-width="0.75"
      stroke-linecap="round"
      fill="none"
    />
    <!-- 目（右・閉じた弧） -->
    <path
      d="M8.1 8.5 Q8.8 7.8 9.5 8.5"
      stroke="white"
      stroke-width="0.75"
      stroke-linecap="round"
      fill="none"
    />
    <!-- 口（ニュートラル） -->
    <path
      d="M5.6 10.7 Q7.3 11.1 9.0 10.7"
      stroke="white"
      stroke-width="0.65"
      stroke-linecap="round"
      fill="none"
    />
  {/if}
</svg>
