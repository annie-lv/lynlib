// Package aqwebsocket 提供 WebSocket 服务启动工具，支持心跳、日志拦截、优雅退出等。
package aqwebsocket

import (
	"fmt"
	"sync"
)

var (
	defaultManager     *ConnectionManager
	defaultManagerOnce sync.Once
)

// GetDefaultManager 获取全局默认连接管理器。
func GetDefaultManager() *ConnectionManager {
	defaultManagerOnce.Do(func() {
		defaultManager = NewConnectionManager()
	})
	return defaultManager
}

// ConnectionManager WebSocket 连接管理器，支持按 key 查找连接。
// 用于 gRPC 服务将处理结果推送到对应的 WebSocket 连接。
type ConnectionManager struct {
	mu     sync.RWMutex
	byAddr map[string]*Connection // 按地址索引
	byKey  map[string]*Connection // 按 key 索引（推荐使用）
}

// NewConnectionManager 创建连接管理器。
func NewConnectionManager() *ConnectionManager {
	return &ConnectionManager{
		byAddr: make(map[string]*Connection),
		byKey:  make(map[string]*Connection),
	}
}

// AddConnection 添加连接。
func (m *ConnectionManager) AddConnection(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byAddr[conn.RemoteAddr()] = conn
}

// RemoveConnection 移除连接。
func (m *ConnectionManager) RemoveConnection(conn *Connection) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byAddr, conn.RemoteAddr())

	// 同时从 key 索引中移除
	if key, ok := conn.GetMetadata("key"); ok {
		if keyStr, ok := key.(string); ok {
			delete(m.byKey, keyStr)
		}
	}
}

// SetKey 为连接设置 key，用于后续按 key 查找连接。
func (m *ConnectionManager) SetKey(conn *Connection, key string) {
	m.mu.Lock()
	defer m.mu.Unlock()

	// 设置连接的元数据
	conn.SetMetadata("key", key)

	// 更新 key 索引
	m.byKey[key] = conn
}

// SendToKey 向指定 key 的连接发送消息（推荐使用）。
func (m *ConnectionManager) SendToKey(key string, message []byte) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, ok := m.byKey[key]
	if !ok {
		return fmt.Errorf("connection not found for key: %s", key)
	}

	return conn.Send(message)
}

// SendToAddr 向指定地址的连接发送消息。
func (m *ConnectionManager) SendToAddr(addr string, message []byte) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, ok := m.byAddr[addr]
	if !ok {
		return fmt.Errorf("connection not found for addr: %s", addr)
	}

	return conn.Send(message)
}

// Broadcast 广播消息给所有连接。
func (m *ConnectionManager) Broadcast(message []byte) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, conn := range m.byAddr {
		_ = conn.Send(message) // 忽略错误，继续发送给其他连接
	}
}

// GetConnectionByKey 根据 key 获取连接。
func (m *ConnectionManager) GetConnectionByKey(key string) (*Connection, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conn, ok := m.byKey[key]
	return conn, ok
}

// GetAllKeys 获取所有已连接的 key 列表。
func (m *ConnectionManager) GetAllKeys() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()

	keys := make([]string, 0, len(m.byKey))
	for key := range m.byKey {
		keys = append(keys, key)
	}
	return keys
}

// GetConnectionCount 获取当前连接数。
func (m *ConnectionManager) GetConnectionCount() int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return len(m.byAddr)
}

// SendToSingleConnection 当只有一个连接时，直接发送消息（无需 key）。
// 如果连接数不为 1，返回错误。
func (m *ConnectionManager) SendToSingleConnection(message []byte) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.byAddr) != 1 {
		return fmt.Errorf("expected exactly 1 connection, but found %d", len(m.byAddr))
	}

	// 获取唯一的连接
	for _, conn := range m.byAddr {
		return conn.Send(message)
	}

	return fmt.Errorf("no connection found")
}

// GetSingleConnection 获取单个连接（如果只有一个连接）。
// 如果连接数不为 1，返回 nil 和 false。
func (m *ConnectionManager) GetSingleConnection() (*Connection, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if len(m.byAddr) != 1 {
		return nil, false
	}

	// 获取唯一的连接
	for _, conn := range m.byAddr {
		return conn, true
	}

	return nil, false
}
