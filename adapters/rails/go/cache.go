package rails

import (
	"bytes"
	"compress/zlib"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/redis/go-redis/v9"
)

// Rails.cache (RedisCacheStore, cache format 7.1). Entry layout: ../DESIGN.md section 5.
const (
	typeMarshal = 0x01
	typeUTF8    = 0x02
	typeBinary  = 0x03
	typeASCII   = 0x04
	compressed  = 0x80
	headerLen   = 2 + 1 + 8 + 4
)

var errNoCache = errors.New("laneshift: the Rails app has no redis cache_store")

func (a *App) cacheKey(key string) string {
	if a.Cfg.Cache == nil || a.Cfg.Cache.Namespace == "" {
		return key
	}
	return a.Cfg.Cache.Namespace + ":" + key
}

// decodeEntry returns found=false for an expired entry.
func (a *App) decodeEntry(raw []byte) (v any, found bool, err error) {
	if !bytes.HasPrefix(raw, []byte{0x00, 0x11}) {
		// increment/decrement counters and raw: true writes have no header
		if n, err := strconv.ParseInt(string(raw), 10, 64); err == nil {
			return n, true, nil
		}
		if len(raw) > 0 && (raw[0] == 0x00 || raw[0] == 0x01) {
			return nil, false, errors.New("laneshift: cache format 7.0 entry; set cache_format_version to 7.1")
		}
		return string(raw), true, nil
	}
	if len(raw) < headerLen {
		return nil, false, errors.New("laneshift: truncated cache entry")
	}
	kind := raw[2]
	expires := math.Float64frombits(binary.LittleEndian.Uint64(raw[3:11]))
	if expires >= 0 && expires <= float64(a.Now().UnixNano())/1e9 {
		return nil, false, nil
	}
	start := headerLen
	if n := int32(binary.LittleEndian.Uint32(raw[11:15])); n > 0 {
		start += int(n)
	}
	if start > len(raw) {
		return nil, false, errors.New("laneshift: truncated cache entry")
	}
	payload := raw[start:]
	if kind&compressed != 0 {
		z, err := zlib.NewReader(bytes.NewReader(payload))
		if err != nil {
			return nil, false, err
		}
		if payload, err = io.ReadAll(z); err != nil {
			return nil, false, err
		}
	}
	switch kind &^ compressed {
	case typeUTF8, typeASCII:
		return string(payload), true, nil
	case typeBinary:
		return payload, true, nil
	case typeMarshal:
		v, err := MarshalLoad(payload)
		return v, err == nil, err
	}
	return nil, false, fmt.Errorf("laneshift: unknown cache entry type %#x", kind)
}

func (a *App) encodeEntry(v any, ttl time.Duration) ([]byte, error) {
	var kind byte
	var payload []byte
	switch x := v.(type) {
	case string:
		kind, payload = typeBinary, []byte(x)
		if utf8.ValidString(x) {
			kind = typeUTF8
		}
	case []byte:
		kind, payload = typeBinary, x
	default:
		p, err := MarshalDump(v)
		if err != nil {
			return nil, err
		}
		kind, payload = typeMarshal, p
	}
	expires := -1.0
	if ttl > 0 {
		expires = float64(a.Now().Add(ttl).UnixNano()) / 1e9
	}
	out := []byte{0x00, 0x11, kind}
	out = binary.LittleEndian.AppendUint64(out, math.Float64bits(expires))
	out = binary.LittleEndian.AppendUint32(out, math.MaxUint32) // version: none
	return append(out, payload...), nil
}

// CacheRead is Rails.cache.read. found=false is a miss.
func (a *App) CacheRead(ctx context.Context, key string) (v any, found bool, err error) {
	if a.Redis == nil {
		return nil, false, errNoCache
	}
	raw, err := a.Redis.Get(ctx, a.cacheKey(key)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false, nil
	} else if err != nil {
		return nil, false, err
	}
	return a.decodeEntry(raw)
}

// CacheWrite is Rails.cache.write; ttl <= 0 never expires.
func (a *App) CacheWrite(ctx context.Context, key string, v any, ttl time.Duration) error {
	if a.Redis == nil {
		return errNoCache
	}
	b, err := a.encodeEntry(v, ttl)
	if err != nil {
		return err
	}
	return a.Redis.Set(ctx, a.cacheKey(key), b, max(ttl, 0)).Err()
}

// CacheDelete is Rails.cache.delete.
func (a *App) CacheDelete(ctx context.Context, key string) error {
	if a.Redis == nil {
		return errNoCache
	}
	return a.Redis.Del(ctx, a.cacheKey(key)).Err()
}

// CacheIncrement is Rails.cache.increment; ttl > 0 applies only when the key has no expiry yet (Redis 7+).
func (a *App) CacheIncrement(ctx context.Context, key string, by int64, ttl time.Duration) (int64, error) {
	if a.Redis == nil {
		return 0, errNoCache
	}
	n, err := a.Redis.IncrBy(ctx, a.cacheKey(key), by).Result()
	if err == nil && ttl > 0 {
		err = a.Redis.ExpireNX(ctx, a.cacheKey(key), ttl).Err()
	}
	return n, err
}
