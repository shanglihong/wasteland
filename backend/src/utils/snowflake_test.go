package utils

import (
	"errors"
	"sync"
	"testing"
)

func TestNewSnowflakeValidation(t *testing.T) {
	if _, err := NewSnowflake(-1); err == nil {
		t.Fatal("NewSnowflake(-1) expected error, got nil")
	}
	if _, err := NewSnowflake(maxNodeID + 1); err == nil {
		t.Fatal("NewSnowflake(max+1) expected error, got nil")
	}
}

func TestSnowflakeUniquenessAndMonotonicity(t *testing.T) {
	gen, err := NewSnowflake(1)
	if err != nil {
		t.Fatalf("NewSnowflake(1) unexpected error: %v", err)
	}

	const goroutines = 8
	const perWorker = 500

	var (
		mu   sync.Mutex
		seen = make(map[string]struct{}, goroutines*perWorker)
		wg   sync.WaitGroup
	)

	for range goroutines {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range perWorker {
				id, genErr := gen.NextIDString()
				if genErr != nil {
					t.Errorf("NextIDString() unexpected error: %v", genErr)
					return
				}
				if id == "" {
					t.Error("expected non-empty snowflake id")
					return
				}
				mu.Lock()
				if _, dup := seen[id]; dup {
					t.Errorf("duplicate snowflake id generated: %s", id)
				}
				seen[id] = struct{}{}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	if len(seen) != goroutines*perWorker {
		t.Fatalf("generated %d unique ids, want %d", len(seen), goroutines*perWorker)
	}
}

func TestSnowflakeClockRollbackAndSequenceOverflow(t *testing.T) {
	gen, err := NewSnowflake(2)
	if err != nil {
		t.Fatalf("NewSnowflake(2) unexpected error: %v", err)
	}

	nowMs := snowflakeEpochMs + 1000
	gen.nowMillis = func() int64 { return nowMs }

	first, err := gen.NextID()
	if err != nil {
		t.Fatalf("NextID() unexpected error: %v", err)
	}
	second, err := gen.NextID()
	if err != nil {
		t.Fatalf("NextID() unexpected error: %v", err)
	}
	if second <= first {
		t.Fatalf("expected strictly increasing ids in same ms: first=%d second=%d", first, second)
	}

	// 模拟同毫秒序列号溢出，验证等待下一毫秒并归零序列号
	gen.sequence = maxSequence
	calls := 0
	gen.nowMillis = func() int64 {
		calls++
		if calls == 1 {
			return nowMs
		}
		nowMs++
		return nowMs
	}
	overflowed, err := gen.NextID()
	if err != nil {
		t.Fatalf("NextID(sequence overflow) unexpected error: %v", err)
	}
	if overflowed <= second || (overflowed&maxSequence) != 0 {
		t.Fatalf("expected next-ms zero-sequence id > %d, got %d (seq=%d)", second, overflowed, overflowed&maxSequence)
	}

	// 模拟时钟回拨
	rollbackMs := nowMs - 1
	gen.nowMillis = func() int64 { return rollbackMs }
	if _, err := gen.NextID(); !errors.Is(err, ErrSnowflakeClockMovedBackwards) {
		t.Fatalf("NextID(clock rollback) error = %v, want %v", err, ErrSnowflakeClockMovedBackwards)
	}

	// 模拟时间早于纪元与超过 41 位上界，且失败不污染生成器状态
	freshGen, _ := NewSnowflake(3)
	freshGen.nowMillis = func() int64 { return snowflakeEpochMs - 1 }
	if _, err := freshGen.NextID(); err == nil {
		t.Fatal("NextID(before epoch) expected error, got nil")
	}
	if freshGen.lastTimestamp != 0 {
		t.Fatalf("expected failed NextID not to mutate lastTimestamp, got %d", freshGen.lastTimestamp)
	}

	freshGen.nowMillis = func() int64 { return snowflakeEpochMs + maxTimestamp + 1 }
	if _, err := freshGen.NextID(); err == nil {
		t.Fatal("NextID(exceeds 41-bit timestamp) expected error, got nil")
	}
	if freshGen.lastTimestamp != 0 {
		t.Fatalf("expected overflow NextID not to mutate lastTimestamp, got %d", freshGen.lastTimestamp)
	}

	// 校验默认单机生成函数
	idStr, err := GenerateSnowflakeID()
	if err != nil || idStr == "" {
		t.Fatalf("GenerateSnowflakeID() = (%q, %v), want non-empty nil error", idStr, err)
	}
}
