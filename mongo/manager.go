package aqmongo

import (
	"context"
	"log"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// mongoClient MongoDB客户端包装
type mongoClient struct {
	uri           string
	client        *mongo.Client
	clientLock    sync.RWMutex
	disableClient []*mongo.Client
}

// newMongoClient 创建新的MongoDB客户端
func newMongoClient(uri string) (*mongoClient, error) {
	client := &mongoClient{
		uri: uri,
	}

	// 初始化连接
	err := client.connect()
	if err != nil {
		return nil, err
	}

	// 启动后台健康检查
	go client.healthCheck()

	return client, nil
}

// connect 建立连接
func (mc *mongoClient) connect() error {
	mc.clientLock.Lock()
	defer mc.clientLock.Unlock()

	// 如果已有连接且正常，直接返回
	if mc.client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if err := mc.client.Ping(ctx, readpref.Primary()); err == nil {
			return nil
		}
		// 连接异常，关闭旧连接
		mc.disableClient = append(mc.disableClient, mc.client)
		mc.client = nil
	}

	// 创建新连接
	clientOption := options.Client().ApplyURI(mc.uri)

	// 设置连接池大小
	if clientOption.MaxPoolSize == nil {
		maxSize := uint64(50)
		clientOption.MaxPoolSize = &maxSize
	}

	if clientOption.MinPoolSize == nil {
		minSize := uint64(20)
		clientOption.MinPoolSize = &minSize
	}

	// 设置超时时间
	timeout := 3 * time.Second
	if clientOption.ConnectTimeout == nil {
		clientOption.ConnectTimeout = &timeout
	}

	if clientOption.SocketTimeout == nil {
		clientOption.SocketTimeout = &timeout
	}

	if clientOption.ServerSelectionTimeout == nil {
		clientOption.ServerSelectionTimeout = &timeout
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	baseClient, err := mongo.Connect(ctx, clientOption)
	if err != nil {
		return err
	}

	// 测试连接
	if err = baseClient.Ping(ctx, readpref.Primary()); err != nil {
		baseClient.Disconnect(ctx)
		return err
	}

	mc.client = baseClient
	return nil
}

// healthCheck 健康检查
func (mc *mongoClient) healthCheck() {
	for {
		time.Sleep(30 * time.Second)
		func() {
			ctx := context.Background()
			defer func() {
				if err := recover(); err != nil {
					log.Printf("mongo health check panic: %v", err)
				}
			}()

			// 清理已禁用的客户端
			if len(mc.disableClient) > 0 {
				for _, dc := range mc.disableClient {
					err := dc.Disconnect(ctx)
					if err != nil {
						log.Printf("mongo disconnect old client error: %v", err)
					}
				}
				mc.disableClient = mc.disableClient[0:0]
			}

			// 检查连接健康
			mc.clientLock.RLock()
			client := mc.client
			mc.clientLock.RUnlock()

			if client != nil {
				pingCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
				defer cancel()
				if err := client.Ping(pingCtx, readpref.Primary()); err != nil {
					log.Printf("mongo ping failed, reconnecting: %v", err)
					// 连接异常，重新连接
					if reconnectErr := mc.connect(); reconnectErr != nil {
						log.Printf("mongo reconnect failed: %v", reconnectErr)
					}
				}
			} else {
				// 没有连接，尝试连接
				if err := mc.connect(); err != nil {
					log.Printf("mongo connect failed: %v", err)
				}
			}
		}()
	}
}

// getClient 获取MongoDB客户端
func (mc *mongoClient) getClient() (*mongo.Client, error) {
	mc.clientLock.RLock()
	client := mc.client
	mc.clientLock.RUnlock()

	if client == nil {
		// 尝试连接
		if err := mc.connect(); err != nil {
			return nil, err
		}
		mc.clientLock.RLock()
		client = mc.client
		mc.clientLock.RUnlock()
	}

	return client, nil
}

// newContext 创建带超时的上下文
func newContext(ctx context.Context) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}

	// 如果上下文已经有超时，直接返回
	if _, hasDeadline := ctx.Deadline(); hasDeadline {
		return ctx
	}

	// 默认30秒超时
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	_ = cancel // 超时会在操作完成后自动取消
	return ctx
}
