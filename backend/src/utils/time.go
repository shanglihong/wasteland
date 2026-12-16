package utils

import "time"

const unixMilliThreshold int64 = 1_000_000_000_000

// NowUTCOr 返回非零时间的 UTC 形式；若传入零值则回退为当前 UTC 时间。
func NowUTCOr(t time.Time) time.Time {
	if t.IsZero() {
		return time.Now().UTC()
	}
	return t.UTC()
}

// NormalizeUTC 将非零时间统一转换为 UTC；零值保持为零值。
func NormalizeUTC(t time.Time) time.Time {
	if t.IsZero() {
		return time.Time{}
	}
	return t.UTC()
}

// LatestTimeUTC 从多个时间中忽略零值，返回最新的 UTC 时间；若全部为零值则返回零值。
func LatestTimeUTC(times ...time.Time) time.Time {
	var latest time.Time
	for _, t := range times {
		if t.IsZero() {
			continue
		}
		candidate := t.UTC()
		if latest.IsZero() || candidate.After(latest) {
			latest = candidate
		}
	}
	return latest
}

// ParseUnixTimestampUTC 将秒级或毫秒级 Unix 时间戳解析为 UTC 时间；非正值返回零值。
func ParseUnixTimestampUTC(ts int64) time.Time {
	if ts <= 0 {
		return time.Time{}
	}
	if ts > unixMilliThreshold {
		return time.UnixMilli(ts).UTC()
	}
	return time.Unix(ts, 0).UTC()
}
