package db

import (
	"context"
	"sync"

	"github.com/annie-lv/lynlib/aqlog"
	"github.com/annie-lv/lynlib/aqmongo"
	"github.com/annie-lv/lynlib/aqmysql"
	"go.uber.org/zap"
)

// Factory 类型
type Factory struct {
}

// NewFactory 所有的db工厂
func NewFactory() Factory {
	return Factory{}
}

// Mongo 创建mongo客户端
// uri MongoDB连接URI，例如: mongodb://localhost:27017/dbname
func (db *Factory) Mongo(uri string) (*aqmongo.Client, error) {
	client, err := aqmongo.NewClient(uri)
	if err != nil {
		aqlog.Error(context.Background(), "创建Mongo客户端失败", zap.String("uri", uri), zap.Error(err))
		return nil, err
	}
	return client, nil
}

// MongoWithName 创建mongo客户端（带名称标识，用于日志）
// name 客户端名称标识
// uri MongoDB连接URI，例如: mongodb://localhost:27017/dbname
func (db *Factory) MongoWithName(name string, uri string) (*aqmongo.Client, error) {
	client, err := aqmongo.NewClient(uri)
	if err != nil {
		aqlog.Error(context.Background(), "创建Mongo客户端失败", zap.String("name", name), zap.String("uri", uri), zap.Error(err))
		return nil, err
	}
	return client, nil
}

// Mysql 创建mysql客户端
// uri MySQL连接URI，例如: user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
func (db *Factory) Mysql(uri string) *aqmysql.Mysql {
	return aqmysql.OpenMysql(uri)
}

// MysqlWithName 创建mysql客户端（带名称标识，用于日志）
// name 客户端名称标识
// uri MySQL连接URI，例如: user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
func (db *Factory) MysqlWithName(name string, uri string) *aqmysql.Mysql {
	mysql := aqmysql.OpenMysql(uri)
	if mysql == nil {
		aqlog.Error(context.Background(), "创建Mysql客户端失败", zap.String("name", name), zap.String("uri", uri))
	}
	return mysql
}

// singleFactory 类型
type singleFactory struct {
	db        Factory
	mongo     map[string]*aqmongo.Client
	mongoLock sync.RWMutex
	mysql     map[string]*aqmysql.Mysql
	mysqlLock sync.RWMutex
}

// Single 单例工厂
var Single singleFactory

func init() {
	Single = singleFactory{
		db:    NewFactory(),
		mongo: make(map[string]*aqmongo.Client),
		mysql: make(map[string]*aqmysql.Mysql),
	}
}

// InitMongo 初始化并存储mongo客户端（推荐在应用启动时调用）
// name 客户端名称标识
// uri MongoDB连接URI，例如: mongodb://localhost:27017/dbname
// 如果该名称的客户端已存在，则直接返回已存在的客户端（幂等操作）
func (sf *singleFactory) InitMongo(name string, uri string) (*aqmongo.Client, error) {
	// 先检查是否已存在（无锁快速路径）
	if cdb, ok := sf.mongo[name]; ok {
		return cdb, nil
	}

	sf.mongoLock.Lock()
	defer sf.mongoLock.Unlock()

	// 双重检查，避免并发创建
	if cdb, ok := sf.mongo[name]; ok {
		return cdb, nil
	}

	// 创建新客户端
	client, err := sf.db.Mongo(uri)
	if err != nil {
		aqlog.Error(context.Background(), "创建Mongo客户端失败", zap.String("name", name), zap.String("uri", uri), zap.Error(err))
		return nil, err
	}

	// 存储到 map
	sf.mongo[name] = client
	return client, nil
}

// Mongo 获取已初始化的mongo客户端
// name 客户端名称标识
// 如果该名称的客户端尚未初始化，返回 nil
// 使用场景：在应用启动时通过 InitMongo 初始化后，在业务代码中使用此方法获取
func (sf *singleFactory) Mongo(name string) *aqmongo.Client {
	sf.mongoLock.RLock()
	defer sf.mongoLock.RUnlock()
	if cdb, ok := sf.mongo[name]; ok {
		return cdb
	}
	return nil
}

// InitMysql 初始化并存储mysql客户端（推荐在应用启动时调用）
// name 客户端名称标识
// uri MySQL连接URI，例如: user:password@tcp(localhost:3306)/dbname?charset=utf8mb4&parseTime=True&loc=Local
// 如果该名称的客户端已存在，则直接返回已存在的客户端（幂等操作）
func (sf *singleFactory) InitMysql(name string, uri string) *aqmysql.Mysql {
	// 先检查是否已存在（无锁快速路径）
	if cdb, ok := sf.mysql[name]; ok {
		return cdb
	}

	sf.mysqlLock.Lock()
	defer sf.mysqlLock.Unlock()

	// 双重检查，避免并发创建
	if cdb, ok := sf.mysql[name]; ok {
		return cdb
	}

	// 创建新客户端
	mysql := sf.db.Mysql(uri)
	if mysql == nil {
		aqlog.Error(context.Background(), "创建Mysql客户端失败", zap.String("name", name), zap.String("uri", uri))
		return nil
	}

	// 存储到 map
	sf.mysql[name] = mysql
	return mysql
}

// Mysql 获取已初始化的mysql客户端
// name 客户端名称标识
// 如果该名称的客户端尚未初始化，返回 nil
// 使用场景：在应用启动时通过 InitMysql 初始化后，在业务代码中使用此方法获取
func (sf *singleFactory) Mysql(name string) *aqmysql.Mysql {
	sf.mysqlLock.RLock()
	defer sf.mysqlLock.RUnlock()
	if cdb, ok := sf.mysql[name]; ok {
		return cdb
	}
	return nil
}
