package uuid

import (
	"crypto/rand"
	"fmt"
)

// New は UUID v4 を生成する
// crypto/rand を使用してランダムなバイト列を生成し、UUID v4 形式にフォーマットする
func New() (string, error) {
	// 16 バイト（128 ビット）のランダムなバイト列を生成
	uuid := make([]byte, 16)
	_, err := rand.Read(uuid)
	if err != nil {
		return "", fmt.Errorf("failed to generate random bytes: %w", err)
	}

	// UUID v4 の仕様に従ってバージョンとバリアントを設定
	// バージョン 4 (0100) をバイト 6 の上位 4 ビットに設定
	uuid[6] = (uuid[6] & 0x0f) | 0x40
	// バリアント (10) をバイト 8 の上位 2 ビットに設定
	uuid[8] = (uuid[8] & 0x3f) | 0x80

	// UUID 形式の文字列にフォーマット: xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx
	return fmt.Sprintf("%x-%x-%x-%x-%x",
		uuid[0:4],
		uuid[4:6],
		uuid[6:8],
		uuid[8:10],
		uuid[10:16]), nil
}
