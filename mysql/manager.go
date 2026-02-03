package aqmysql

import (
	"context"
	"log"
	"sync"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// mysqlClient MySQL客户端包装
type mysqlClient struct {
	dsn        string
	db         *gorm.DB
	dbLock     sync.RWMutex
	disableDBs []*gorm.DB
}

// newMysqlClient 创建新的MySQL客户端
func newMysqlClient(dsn string) *mysqlClient {
	client := &mysqlClient{
		dsn: dsn,
	}

	// 初始化连接
	_ = client.connect()

	// 启动后台健康检查
	go client.healthCheck()

	return client
}

// connect 建立连接
func (mc *mysqlClient) connect() error {
	mc.dbLock.Lock()
	defer mc.dbLock.Unlock()

	// 如果已有连接且正常，直接返回
	if mc.db != nil {
		sqlDB, err := mc.db.DB()
		if err == nil {
			ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
			defer cancel()
			if err := sqlDB.PingContext(ctx); err == nil {
				return nil
			}
		}
		// 连接异常，关闭旧连接
		if sqlDB != nil {
			mc.disableDBs = append(mc.disableDBs, mc.db)
		}
		mc.db = nil
	}

	// 创建新连接
	db, err := gorm.Open(mysql.Open(mc.dsn), &gorm.Config{})
	if err != nil {
		return err
	}

	// 配置连接池
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}

	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)
	sqlDB.SetConnMaxLifetime(time.Hour)

	// 测试连接
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err = sqlDB.PingContext(ctx); err != nil {
		sqlDB.Close()
		return err
	}

	mc.db = db
	return nil
}

// healthCheck 健康检查
func (mc *mysqlClient) healthCheck() {
	for {
		time.Sleep(30 * time.Second)
		func() {
			defer func() {
				if err := recover(); err != nil {
					log.Printf("mysql health check panic: %v", err)
				}
			}()

			// 清理已禁用的连接
			if len(mc.disableDBs) > 0 {
				for _, disableDB := range mc.disableDBs {
					sqlDB, err := disableDB.DB()
					if err == nil {
						_ = sqlDB.Close()
					}
				}
				mc.disableDBs = mc.disableDBs[0:0]
			}

			// 检查连接健康
			mc.dbLock.RLock()
			db := mc.db
			mc.dbLock.RUnlock()

			if db != nil {
				sqlDB, err := db.DB()
				if err == nil {
					pingCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
					defer cancel()
					if err := sqlDB.PingContext(pingCtx); err != nil {
						log.Printf("mysql ping failed, reconnecting: %v", err)
						// 连接异常，重新连接
						mc.dbLock.Lock()
						mc.db = nil
						mc.dbLock.Unlock()
						if reconnectErr := mc.connect(); reconnectErr != nil {
							log.Printf("mysql reconnect failed: %v", reconnectErr)
						}
					}
				}
			} else {
				// 没有连接，尝试连接
				if err := mc.connect(); err != nil {
					log.Printf("mysql connect failed: %v", err)
				}
			}
		}()
	}
}

// GetDB 获取数据库连接
func (mc *mysqlClient) GetDB() (*gorm.DB, string, error) {
	mc.dbLock.RLock()
	db := mc.db
	mc.dbLock.RUnlock()

	if db == nil {
		// 尝试连接
		if err := mc.connect(); err != nil {
			return nil, mc.dsn, err
		}
		mc.dbLock.RLock()
		db = mc.db
		mc.dbLock.RUnlock()
	}

	return db, mc.dsn, nil
}
