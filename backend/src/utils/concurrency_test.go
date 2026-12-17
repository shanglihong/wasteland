package utils

import (
	"context"
	"errors"
	"sync/atomic"
	"testing"
	"time"
)

func TestFetchWithFallback(t *testing.T) {
	t.Parallel()

	// 1. 抓取成功且有效 -> 写入缓存并返回
	var saved []int
	got := FetchWithFallback(
		context.Background(),
		time.Second,
		func(_ context.Context) ([]int, error) { return []int{1, 2}, nil },
		func(v []int) bool { return len(v) > 0 },
		func(_ context.Context, v []int) error { saved = v; return nil },
		func(_ context.Context) ([]int, error) { t.Fatal("should not load cache on success"); return nil, nil },
		nil,
	)
	if len(got) != 2 || len(saved) != 2 {
		t.Fatalf("unexpected success path: got=%v saved=%v", got, saved)
	}

	// 2. 抓取失败 -> 触发告警并读取兜底缓存
	var stages []string
	fallback := FetchWithFallback(
		context.Background(),
		time.Second,
		func(_ context.Context) ([]int, error) { return nil, errors.New("upstream down") },
		func(v []int) bool { return len(v) > 0 },
		nil,
		func(_ context.Context) ([]int, error) { return []int{9}, nil },
		func(stage string, _ error) { stages = append(stages, stage) },
	)
	if len(fallback) != 1 || fallback[0] != 9 || len(stages) != 1 || stages[0] != "fetch" {
		t.Fatalf("unexpected fallback path: got=%v stages=%v", fallback, stages)
	}

	// 3. 抓取空切片且缓存也失败 -> 返回零值
	stages = nil
	empty := FetchWithFallback(
		context.Background(),
		time.Second,
		func(_ context.Context) ([]int, error) { return nil, nil },
		func(v []int) bool { return len(v) > 0 },
		nil,
		func(_ context.Context) ([]int, error) { return nil, errors.New("cache miss") },
		func(stage string, _ error) { stages = append(stages, stage) },
	)
	if len(empty) != 0 || len(stages) != 2 || stages[0] != "empty" || stages[1] != "load_cache" {
		t.Fatalf("unexpected empty+miss path: got=%v stages=%v", empty, stages)
	}
}

func TestParallelMap_OrderConcurrencyLimitAndCancel(t *testing.T) {
	t.Parallel()

	// 空输入安全返回
	if got := ParallelMap(context.Background(), []int(nil), 2, func(_ context.Context, v int) int { return v }); len(got) != 0 {
		t.Fatalf("expected empty result for nil input, got %v", got)
	}

	// 验证结果按原索引保序且峰值并发不超过限制
	items := []int{1, 2, 3, 4, 5, 6, 7, 8}
	var current, peak atomic.Int32
	got := ParallelMap(context.Background(), items, 3, func(_ context.Context, v int) int {
		inFlight := current.Add(1)
		for {
			prev := peak.Load()
			if inFlight <= prev || peak.CompareAndSwap(prev, inFlight) {
				break
			}
		}
		time.Sleep(10 * time.Millisecond)
		current.Add(-1)
		return v * 10
	})

	if peak.Load() > 3 {
		t.Fatalf("peak concurrency = %d, want <= 3", peak.Load())
	}
	for i, v := range items {
		if got[i] != v*10 {
			t.Fatalf("got[%d] = %d, want %d", i, got[i], v*10)
		}
	}

	// 验证 ctx 取消后跳过未领取任务
	ctx, cancel := context.WithCancel(context.Background())
	var executed atomic.Int32
	_ = ParallelMap(ctx, items, 1, func(_ context.Context, v int) int {
		executed.Add(1)
		if v == 2 {
			cancel()
		}
		return v
	})
	if executed.Load() != 2 {
		t.Fatalf("expected 2 items executed before cancel, got %d", executed.Load())
	}
}

func TestParallelMap_RecoversWorkerPanic(t *testing.T) {
	t.Parallel()

	t.Run("propagates worker panic to caller goroutine without deadlock", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected ParallelMap to re-panic in caller goroutine")
			}
			if r != "boom-3" {
				t.Fatalf("recovered panic = %v, want boom-3", r)
			}
		}()

		_ = ParallelMap(context.Background(), []int{1, 2, 3, 4, 5}, 3, func(_ context.Context, v int) int {
			if v == 3 {
				panic("boom-3")
			}
			return v * 2
		})
	})

	t.Run("handles concurrent panics across multiple workers cleanly", func(t *testing.T) {
		defer func() {
			r := recover()
			if r == nil {
				t.Fatal("expected ParallelMap to re-panic when multiple workers panic")
			}
		}()

		_ = ParallelMap(context.Background(), []int{1, 2, 3, 4, 5, 6}, 4, func(_ context.Context, v int) int {
			if v%2 == 0 {
				panic(v)
			}
			return v
		})
	})
}

func TestExclusiveKeyGate(t *testing.T) {
	t.Parallel()

	var gate ExclusiveKeyGate

	// 1. 全量独占阻塞全量与任意单 Key
	releaseAll, ok := gate.TryLockAll()
	if !ok || releaseAll == nil {
		t.Fatal("expected initial TryLockAll to succeed")
	}
	if _, ok := gate.TryLockAll(); ok {
		t.Fatal("expected concurrent TryLockAll to fail")
	}
	if _, ok := gate.TryLockKey("u1"); ok {
		t.Fatal("expected TryLockKey to fail while all locked")
	}
	releaseAll()
	releaseAll() // 幂等调用安全

	// 2. 不同 Key 可并发，同 Key 互斥，且任意 Key 占用时阻塞全量
	releaseU1, ok := gate.TryLockKey("u1")
	if !ok {
		t.Fatal("expected TryLockKey(u1) to succeed")
	}
	releaseU2, ok := gate.TryLockKey("u2")
	if !ok {
		t.Fatal("expected TryLockKey(u2) to succeed concurrently with u1")
	}
	if _, ok := gate.TryLockKey("u1"); ok {
		t.Fatal("expected duplicate TryLockKey(u1) to fail")
	}
	if _, ok := gate.TryLockAll(); ok {
		t.Fatal("expected TryLockAll to fail while keys are active")
	}

	releaseU1()
	releaseU1() // 幂等
	// u2 仍在运行，全量仍应被阻塞
	if _, ok := gate.TryLockAll(); ok {
		t.Fatal("expected TryLockAll to fail while u2 is still active")
	}

	releaseU2()
	releaseAll2, ok := gate.TryLockAll()
	if !ok {
		t.Fatal("expected TryLockAll to succeed after all keys released")
	}
	releaseAll2()
}
