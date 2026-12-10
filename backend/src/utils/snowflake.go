package utils

import (
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"
)

const (
	// snowflakeEpochMs 自定义纪元：2026-01-01T00:00:00Z（毫秒）。
	snowflakeEpochMs int64 = 1767225600000
	timestampBits    uint8 = 41
	nodeBits         uint8 = 10
	sequenceBits     uint8 = 12
	maxTimestamp     int64 = (1 << timestampBits) - 1
	maxNodeID        int64 = (1 << nodeBits) - 1
	maxSequence      int64 = (1 << sequenceBits) - 1
	nodeShift              = sequenceBits
	timestampShift         = nodeBits + sequenceBits
)

var (
	// ErrSnowflakeClockMovedBackwards 表示系统时钟发生回拨，拒绝生成可能冲突的 ID。
	ErrSnowflakeClockMovedBackwards = errors.New("snowflake clock moved backwards")

	defaultSnowflakeOnce sync.Once
	defaultSnowflake     *Snowflake
)

// Snowflake 提供基于 64 位雪花算法的并发安全唯一 ID 生成器（41 位时间戳 + 10 位节点 + 12 位序列）。
type Snowflake struct {
	mu            sync.Mutex
	nodeID        int64
	lastTimestamp int64
	sequence      int64
	nowMillis     func() int64
}

// NewSnowflake 创建指定节点 ID（0~1023）的雪花算法生成器。
func NewSnowflake(nodeID int64) (*Snowflake, error) {
	if nodeID < 0 || nodeID > maxNodeID {
		return nil, fmt.Errorf("snowflake nodeID must be between 0 and %d, got %d", maxNodeID, nodeID)
	}
	return &Snowflake{
		nodeID:    nodeID,
		nowMillis: func() int64 { return time.Now().UnixMilli() },
	}, nil
}

// NextID 生成下一个全局唯一 64 位正整数 ID。
func (s *Snowflake) NextID() (int64, error) {
	if s == nil {
		return 0, errors.New("snowflake generator is nil")
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	now := s.nowMillis()
	if now < s.lastTimestamp {
		return 0, fmt.Errorf("%w: last=%d now=%d", ErrSnowflakeClockMovedBackwards, s.lastTimestamp, now)
	}

	var nextSeq int64
	if now == s.lastTimestamp {
		nextSeq = (s.sequence + 1) & maxSequence
		if nextSeq == 0 {
			for now == s.lastTimestamp {
				time.Sleep(time.Millisecond)
				now = s.nowMillis()
				if now < s.lastTimestamp {
					return 0, fmt.Errorf("%w: last=%d now=%d", ErrSnowflakeClockMovedBackwards, s.lastTimestamp, now)
				}
			}
		}
	}

	elapsed := now - snowflakeEpochMs
	if elapsed < 0 || elapsed > maxTimestamp {
		return 0, fmt.Errorf("snowflake timestamp offset %d out of valid range [0, %d]", elapsed, maxTimestamp)
	}

	s.lastTimestamp = now
	s.sequence = nextSeq

	return (elapsed << timestampShift) | (s.nodeID << nodeShift) | nextSeq, nil
}

// NextIDString 生成字符串形式的雪花 ID，避免前端 JS 53 位安全整数精度丢失。
func (s *Snowflake) NextIDString() (string, error) {
	id, err := s.NextID()
	if err != nil {
		return "", err
	}
	return strconv.FormatInt(id, 10), nil
}

// GenerateSnowflakeID 使用单机默认节点（nodeID=1）生成字符串雪花 ID。
func GenerateSnowflakeID() (string, error) {
	defaultSnowflakeOnce.Do(func() {
		defaultSnowflake, _ = NewSnowflake(1)
	})
	return defaultSnowflake.NextIDString()
}
