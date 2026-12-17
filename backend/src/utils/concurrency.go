package utils

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
)

// FetchWithFallback 在指定超时内执行主抓取函数；
// 若抓取成功且满足 isValid，则尝试写入兜底缓存并返回新数据；
// 否则触发 onWarn（可选）并尝试读取兜底缓存返回，兜底失败时返回 T 的零值。
func FetchWithFallback[T any](
	ctx context.Context,
	timeout time.Duration,
	fetch func(ctx context.Context) (T, error),
	isValid func(T) bool,
	saveCache func(ctx context.Context, value T) error,
	loadCache func(ctx context.Context) (T, error),
	onWarn func(stage string, err error),
) T {
	var zero T
	if fetch == nil {
		return zero
	}

	fetchCtx := ctx
	var cancel context.CancelFunc
	if timeout > 0 {
		fetchCtx, cancel = context.WithTimeout(ctx, timeout)
		defer cancel()
	}

	val, err := fetch(fetchCtx)
	if err == nil && (isValid == nil || isValid(val)) {
		if saveCache != nil {
			if saveErr := saveCache(ctx, val); saveErr != nil && onWarn != nil {
				onWarn("save_cache", saveErr)
			}
		}
		return val
	}

	if onWarn != nil {
		if err != nil {
			onWarn("fetch", err)
		} else {
			onWarn("empty", nil)
		}
	}

	if loadCache == nil {
		return zero
	}
	cached, cacheErr := loadCache(ctx)
	if cacheErr != nil {
		if onWarn != nil {
			onWarn("load_cache", cacheErr)
		}
		return zero
	}
	return cached
}

// ParallelMap 使用固定规模 worker 池并发对 items 执行 fn，并按原索引顺序返回结果切片。
// 当 concurrency <= 0 时不限制并发度（等效于 len(items)）；
// 若 ctx 在领取后续任务前已取消，则跳过未启动的项，对应索引保持 R 的零值。
func ParallelMap[T any, R any](
	ctx context.Context,
	items []T,
	concurrency int,
	fn func(ctx context.Context, item T) R,
) []R {
	n := len(items)
	if n == 0 || fn == nil {
		return make([]R, n)
	}
	if ctx == nil {
		ctx = context.Background()
	}

	workers := concurrency
	if workers <= 0 || workers > n {
		workers = n
	}

	results := make([]R, n)
	var next atomic.Int64
	var panicOnce sync.Once
	var panicked bool
	var panicVal any
	var wg sync.WaitGroup
	wg.Add(workers)

	for w := 0; w < workers; w++ {
		go func() {
			defer wg.Done()
			defer func() {
				if r := recover(); r != nil {
					panicOnce.Do(func() {
						panicked = true
						panicVal = r
					})
				}
			}()
			for {
				if ctx.Err() != nil {
					return
				}
				idx := int(next.Add(1) - 1)
				if idx >= n {
					return
				}
				results[idx] = fn(ctx, items[idx])
			}
		}()
	}

	wg.Wait()
	if panicked {
		panic(panicVal)
	}
	return results
}

// ExclusiveKeyGate 提供“全量独占 + 单 Key 并发互斥”的非阻塞防重入控制（零值可用、并发安全）：
// - 全量加锁与任意全量或单 Key 互斥；
// - 同一 Key 不可并发重入，不同 Key 允许并发执行；
// - 返回的 release 函数幂等安全，可安全配合 defer 调用。
type ExclusiveKeyGate struct {
	mu         sync.Mutex
	allLocked  bool
	activeKeys map[string]struct{}
}

// TryLockAll 尝试获取全量独占锁；若当前已有全量或任意单 Key 正在执行，则返回 (nil, false)。
func (g *ExclusiveKeyGate) TryLockAll() (func(), bool) {
	g.mu.Lock()
	if g.allLocked || len(g.activeKeys) > 0 {
		g.mu.Unlock()
		return nil, false
	}
	g.allLocked = true
	g.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			g.allLocked = false
			g.mu.Unlock()
		})
	}, true
}

// TryLockKey 尝试获取指定 Key 的互斥锁；若当前正在全量独占或同 Key 已加锁，则返回 (nil, false)。
func (g *ExclusiveKeyGate) TryLockKey(key string) (func(), bool) {
	g.mu.Lock()
	if g.allLocked {
		g.mu.Unlock()
		return nil, false
	}
	if g.activeKeys == nil {
		g.activeKeys = make(map[string]struct{})
	}
	if _, busy := g.activeKeys[key]; busy {
		g.mu.Unlock()
		return nil, false
	}
	g.activeKeys[key] = struct{}{}
	g.mu.Unlock()

	var once sync.Once
	return func() {
		once.Do(func() {
			g.mu.Lock()
			delete(g.activeKeys, key)
			g.mu.Unlock()
		})
	}, true
}
