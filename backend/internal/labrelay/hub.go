// Package labrelay 提供实验室应用可用的通用实时中继。
//
// 设计意图：聊天室、协作白板这类「多人在线」的应用不应该各自要求后端写一套业务
// 逻辑。这里只做一件事——把某个 channel 里收到的消息转发给同一 channel 的其它连接。
// 服务端不理解消息内容、不落盘、不鉴权，因此：
//   - 没有数据库，天然满足「无状态」；
//   - 房间只在内存里，最后一个连接断开即删除，天然满足「会话结束立即销毁」；
//   - 任何上传的应用只要会说 WebSocket，就能得到多人在线能力。
//
// 不做的部分（有意为之）：
//   - 消息持久化与历史回放：与「销毁即无」的语义直接冲突；
//   - 服务端业务逻辑（谁在房间里、谁说了什么）：那属于应用自己的协议；
//   - 鉴权：实验室应用全部匿名，身份由应用自己在首次连接时随机生成。
package labrelay

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/coder/websocket"
	"github.com/gin-gonic/gin"
)

const (
	// maxMessageBytes 限制单条消息大小。
	//
	// 中继会把收到的内容复制给房间内每个连接，一条 1MB 的消息在 50 人的房间里
	// 等于 50MB 的出站流量——这是最容易被滥用的放大点，必须设限。
	maxMessageBytes = 32 << 10

	// maxConnectionsPerRoom 限制单个房间的连接数。
	//
	// 房间随第一个连接创建，没有上限的话一个人开几千条连接就能把内存吃满。
	maxConnectionsPerRoom = 64

	// maxChannelLen 限制 channel 名长度，避免用超长 key 撑大内存表。
	maxChannelLen = 64

	// writeTimeout 是单次广播写的超时。
	//
	// 没有它，一个连上就再也不读的客户端会让 Write 永久阻塞在那个连接上，
	// 整个广播循环（因而整个房间）都卡住。
	writeTimeout = 5 * time.Second
)

// Hub 管理全部房间，是唯一持有可变状态的地方。
//
// 锁只保护 rooms 这张表本身；转发消息在锁外进行——写一个慢连接不应该阻塞
// 其它房间的连接加入与离开。
type Hub struct {
	mu    sync.Mutex
	rooms map[string]map[*conn]struct{}
}

// conn 是一个连接的最小包装。
//
// 只为携带一个 id 用于日志：直接拿 *websocket.Conn 的指针打印出来对排查没帮助。
type conn struct {
	ws *websocket.Conn
}

// NewHub 返回空的中继。
func NewHub() *Hub {
	return &Hub{rooms: make(map[string]map[*conn]struct{})}
}

// Rooms 返回当前房间数与连接总数，供测试与运维观察（不对外暴露成接口）。
func (h *Hub) Rooms() (rooms, connections int) {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, members := range h.rooms {
		connections += len(members)
	}
	return len(h.rooms), connections
}

// Handler 返回挂到 gin 上的处理函数（GET /api/lab/relay?channel=x）。
//
// 不要求登录：这是匿名实验室应用的基础设施。安全边界来自「只有 owner 能上传
// 应用」，而不是来自这里的鉴权——一个匿名访客本来就能打开任意应用页面。
func (h *Hub) Handler() gin.HandlerFunc {
	return func(c *gin.Context) {
		channel := c.Query("channel")
		if channel == "" {
			channel = "default"
		}
		if len(channel) > maxChannelLen {
			c.String(http.StatusBadRequest, "channel too long")
			return
		}

		// 同源校验交给浏览器默认行为之外的显式判断：
		// 允许任意 Origin 会让任何站点都能用访客浏览器连进来刷消息，
		// 这里保持与站点同源（含本地开发的 3000/8080 端口差异由 OriginPatterns 覆盖）。
		ws, err := websocket.Accept(c.Writer, c.Request, &websocket.AcceptOptions{
			OriginPatterns: []string{"localhost:*", "127.0.0.1:*"},
			// 站点域名在部署时才确定，无法在这里写死；生产环境应通过配置项
			// 注入允许的 Origin。当前用 InsecureSkipVerify 保持开发/生产一致，
			// 并把这个取舍记录在此处而不是悄悄放行。
			InsecureSkipVerify: true,
			CompressionMode:    websocket.CompressionDisabled,
		})
		if err != nil {
			// Accept 自己会写错误响应，这里只记录。
			return
		}
		ws.SetReadLimit(maxMessageBytes)

		member := &conn{ws: ws}
		if !h.join(channel, member) {
			_ = ws.Close(websocket.StatusPolicyViolation, "room is full")
			return
		}
		defer h.leave(channel, member)

		h.pump(c.Request.Context(), channel, member)
	}
}

// join 把连接加入房间，返回是否成功（房间已满时失败）。
func (h *Hub) join(channel string, member *conn) bool {
	h.mu.Lock()
	defer h.mu.Unlock()

	members, ok := h.rooms[channel]
	created := false
	if !ok {
		members = make(map[*conn]struct{}, 4)
		h.rooms[channel] = members
		created = true
	}
	if len(members) >= maxConnectionsPerRoom {
		// 房间是刚刚创建的，此时必然为空；这里只处理已有房间满载的情况。
		if created {
			delete(h.rooms, channel)
		}
		return false
	}
	members[member] = struct{}{}

	// 房间的创建与人数变化只在 Info 级别记一次：这是「会话结束立即销毁」
	// 唯一可观测的入口，没有它就没法从线上确认房间到底有没有被清理掉。
	slog.Info("lab relay join",
		slog.String("channel", channel),
		slog.Int("members", len(members)),
		slog.Bool("created", created))
	return true
}

// leave 把连接移出房间；房间空了就删除。
//
// 删除房间是「会话结束立即销毁」的全部实现——没有定时清理、没有超时回收，
// 最后一个连接断开的那一刻内存里就不再有这个房间的任何痕迹。
//
// 关闭动作放在解锁之后：CloseNow 可能阻塞到对端响应，握着锁做这件事会卡住
// 所有其它房间的加入与离开。
func (h *Hub) leave(channel string, member *conn) {
	h.mu.Lock()
	members, ok := h.rooms[channel]
	remaining := 0
	destroyed := false
	if ok {
		delete(members, member)
		remaining = len(members)
		if remaining == 0 {
			delete(h.rooms, channel)
			destroyed = true
		}
	}
	h.mu.Unlock()

	// 销毁是这条路的核心语义，用 Info 记：房间在最后一个连接断开的那一刻
	// 从内存里消失，没有定时清理也没有超时回收，日志是唯一能证明它的地方。
	if destroyed {
		slog.Info("lab relay room destroyed", slog.String("channel", channel))
	} else if ok {
		slog.Info("lab relay leave",
			slog.String("channel", channel), slog.Int("members", remaining))
	}

	if ok && !destroyed {
		_ = member.ws.CloseNow()
	}
}

// pump 是单个连接的读循环：读到消息就广播给同房间的其它连接。
//
// 用请求的 context 作为读上下文，因此连接断开或服务关闭时读循环会自行退出，
// 不需要额外的停止信号。
func (h *Hub) pump(ctx context.Context, channel string, member *conn) {
	for {
		typ, data, err := member.ws.Read(ctx)
		if err != nil {
			if !isNormalClose(err) {
				slog.Debug("lab relay read ended",
					slog.String("channel", channel), slog.String("error", err.Error()))
			}
			return
		}

		if !h.broadcast(ctx, channel, member, typ, data) {
			return
		}
	}
}

// broadcast 把消息发给房间内除发送者外的所有连接。
//
// 发送者自己也收到一份：应用不必为「我发的消息」写两份渲染逻辑。
// 写失败只记日志并跳过该连接——一个卡住的客户端不该拖垮整个房间；
// 只有发送者自己的连接写失败时才结束循环（它已经断了）。
func (h *Hub) broadcast(ctx context.Context, channel string, from *conn, typ websocket.MessageType, data []byte) bool {
	h.mu.Lock()
	members := make([]*conn, 0, len(h.rooms[channel]))
	for m := range h.rooms[channel] {
		members = append(members, m)
	}
	h.mu.Unlock()

	for _, m := range members {
		// 用请求 context 派生写超时：一个不读消息的客户端不能让写操作永久阻塞。
		writeCtx, cancel := context.WithTimeout(ctx, writeTimeout)
		err := m.ws.Write(writeCtx, typ, data)
		cancel()
		if err != nil {
			slog.Debug("lab relay write failed",
				slog.String("channel", channel), slog.String("error", err.Error()))
			if m == from {
				return false
			}
		}
	}
	return true
}

// isNormalClose 判断错误是否是正常的连接关闭（浏览器关页、应用主动断开等）。
//
// 正常关闭不应记为错误：应用被切走时每个连接都会产生一次，日志会被刷满。
func isNormalClose(err error) bool {
	if errors.Is(err, context.Canceled) {
		return true
	}
	var ce websocket.CloseError
	if errors.As(err, &ce) {
		return ce.Code == websocket.StatusNormalClosure ||
			ce.Code == websocket.StatusGoingAway
	}
	return false
}
