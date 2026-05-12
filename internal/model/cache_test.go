package model

import (
	"strings"
	"testing"
)

func TestContentHash_SameContent(t *testing.T) {
	h1 := contentHash("hello world")
	h2 := contentHash("hello world")

	if h1 != h2 {
		t.Fatalf("相同内容哈希应相等: %s != %s", h1, h2)
	}
	if len(h1) != 32 {
		t.Fatalf("MD5 哈希应为 32 位: got %d", len(h1))
	}
}

func TestContentHash_DifferentContent(t *testing.T) {
	h1 := contentHash("hello")
	h2 := contentHash("world")

	if h1 == h2 {
		t.Fatal("不同内容哈希不应相等")
	}
}

func TestCacheKey_Format(t *testing.T) {
	key := cacheKey("测试内容")

	if !strings.HasPrefix(key, "audit:cache:") {
		t.Fatalf("缓存键前缀应为 audit:cache:，got: %s", key)
	}
}

func TestCacheKey_SameContentSameKey(t *testing.T) {
	k1 := cacheKey("same content")
	k2 := cacheKey("same content")

	if k1 != k2 {
		t.Fatalf("相同内容应生成相同缓存键: %s != %s", k1, k2)
	}
}
