package ws

import (
	"context"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const chanPrefix = "ws:map:"

// RedisHub wraps Hub, thêm Redis Pub/Sub để support multi-instance.
type RedisHub struct {
	*Hub
	rdb        *redis.Client
	log        *slog.Logger
	instanceID string // để filter message do chính mình publish (tránh broadcast 2 lần)
}

// Message format publish lên Redis.
// Dùng binary thẳng — prepend instanceID để filter.
// Hoặc dùng struct với encoding nếu cần metadata thêm.
type redisMsg struct {
	SenderInstance string
	MapID          string
	Data           []byte
}

func NewRedisHub(h *Hub, rdb *redis.Client, instanceID string, log *slog.Logger) *RedisHub {
	return &RedisHub{
		Hub:        h,
		rdb:        rdb,
		log:        log,
		instanceID: instanceID,
	}
}

// BroadcastToMap override Hub.BroadcastToMap — thêm Redis publish.
func (rh *RedisHub) BroadcastToMap(mapID string, data []byte, excludeConn *Conn) {
	// 1. Broadcast local trước (latency thấp nhất cho players cùng instance).
	rh.Hub.BroadcastToMap(mapID, data, excludeConn)

	// 2. Publish lên Redis để các instance khác nhận.
	// Fire-and-forget — không block hot path.
	go func() {
		payload := encodeRedisMsg(rh.instanceID, data)
		channel := chanPrefix + mapID
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		defer cancel()
		if err := rh.rdb.Publish(ctx, channel, payload).Err(); err != nil {
			rh.log.Warn("redis publish failed", "channel", channel, "err", err)
		}
	}()
}

// StartSubscriber chạy goroutine subscribe tất cả map channels.
// Gọi 1 lần khi khởi động service.
func (rh *RedisHub) StartSubscriber(ctx context.Context) {
	go rh.subscribeLoop(ctx)
}

func (rh *RedisHub) subscribeLoop(ctx context.Context) {
	pubsub := rh.rdb.PSubscribe(ctx, chanPrefix+"*")
	defer pubsub.Close()

	rh.log.Info("redis subscriber started", "pattern", chanPrefix+"*")

	ch := pubsub.Channel()
	for {
		select {
		case <-ctx.Done():
			rh.log.Info("redis subscriber stopped")
			return
		case msg, ok := <-ch:
			if !ok {
				rh.log.Warn("redis pubsub channel closed, restarting...")
				// Reconnect — đơn giản nhất là restart goroutine.
				// Production: thêm backoff retry.
				go rh.subscribeLoop(ctx)
				return
			}
			rh.handleRemoteMessage(msg)
		}
	}
}

func (rh *RedisHub) handleRemoteMessage(msg *redis.Message) {
	senderID, data, err := decodeRedisMsg([]byte(msg.Payload))
	if err != nil {
		rh.log.Warn("decode redis msg failed", "err", err)
		return
	}

	// Bỏ qua message do chính instance này publish — đã broadcast local rồi.
	if senderID == rh.instanceID {
		return
	}

	// Extract mapID từ channel name: "ws:map:{mapID}" → "{mapID}"
	mapID := msg.Channel[len(chanPrefix):]

	// Broadcast local, không exclude ai (excludeConn đã được handle bên publisher).
	rh.Hub.BroadcastToMap(mapID, data, nil)
}
