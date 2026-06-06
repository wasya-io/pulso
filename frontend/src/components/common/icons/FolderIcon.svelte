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
  <!-- フォルダ本体（後ろのタブ付き） -->
  <path
    d="M1 4.5C1 3.67 1.67 3 2.5 3H5.5L7 4.5H13.5C14.33 4.5 15 5.17 15 6V12.5C15 13.33 14.33 14 13.5 14H2.5C1.67 14 1 13.33 1 12.5V4.5Z"
    fill="currentColor"
    opacity="0.85"
  />
  <!-- フォルダ前面（明るめ） -->
  <rect x="1" y="5.5" width="14" height="8.5" rx="1.5" fill="currentColor" opacity="0.95" />

  <!-- 顔：選択中（微笑み） -->
  {#if selected}
    <!-- 目（左・丸く開いた） -->
    <circle cx="5.8" cy="9.2" r="0.9" fill="white" />
    <!-- 目（右・丸く開いた） -->
    <circle cx="10.2" cy="9.2" r="0.9" fill="white" />
    <!-- 口（スマイル） -->
    <path
      d="M5.8 11.2 Q8 12.8 10.2 11.2"
      stroke="white"
      stroke-width="0.8"
      stroke-linecap="round"
      fill="none"
    />
  {:else}
    <!-- 目（左・閉じた弧） -->
    <path
      d="M5.1 9.2 Q5.8 8.5 6.5 9.2"
      stroke="white"
      stroke-width="0.8"
      stroke-linecap="round"
      fill="none"
    />
    <!-- 目（右・閉じた弧） -->
    <path
      d="M9.5 9.2 Q10.2 8.5 10.9 9.2"
      stroke="white"
      stroke-width="0.8"
      stroke-linecap="round"
      fill="none"
    />
    <!-- 口（ニュートラル） -->
    <path
      d="M6.2 11.4 Q8 11.8 9.8 11.4"
      stroke="white"
      stroke-width="0.7"
      stroke-linecap="round"
      fill="none"
    />
  {/if}
</svg>
