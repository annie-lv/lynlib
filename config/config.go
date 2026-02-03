// Package config 配置信息管理器
//
// 负责项目所有配置信息管理，提供特定类型的配置解析和通用类型的解析
package config

import (
	"flag"
	"fmt"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/olebedev/config"
)

// ProjectInitConfig 项目使用的配置
type ProjectInitConfig struct {
	LogLevel string
	Port     int
	RunMode  string
	LogFile  string
}

// DBConfig 配置信息
type DBConfig struct {
	URI string `key:"uri"`
}

// CodisConfig codis 配置
// uri: "ip or ns"
type CodisConfig DBConfig

// MysqlConfig mysql 配置
// uri: "ip or ns"
type MysqlConfig DBConfig

// MongoConfig 配置
// uri: "ip or ns"
type MongoConfig DBConfig

// RMQConfig 配置
// uri: "ip or ns".
// exchange: 路由
// exchange_type: 路由类型 支持 topic fanout direct headers
// binding_key: 队列使用绑定的key
// queue_name: 队列使用 队列名称
type RMQConfig struct {
	URI          string `key:"uri"`
	Exchange     string `key:"exchange"`
	ExchangeType string `key:"exchange_type"`
	BindingKey   string `key:"binding_key"`
	QueueName    string `key:"queue_name"`
}

// ElasticsearchConfig 配置
// uri: "ip or ns"
type ElasticsearchConfig DBConfig

// APIConfig 配置
type APIConfig struct {
	URI string
}

// ClickHouseConfig 配置
type ClickHouseConfig DBConfig

// BloomFilterConfig 配置
//
// codis_name: 配置中codis的名称，
// count: 预计存储的数量，
// error_rate: 容忍的错误率，
// key: 对应redis 中的key
// python: 是否是python迁移
type BloomFilterConfig struct {
	CodisName string  `key:"codis_name"`
	Count     uint64  `key:"count"`
	ErrRate   float64 `key:"error_rate"`
	Key       string  `key:"key"`
	IsPython  bool    `key:"python"`
}

var (
	// ProjectConfig 项目配置
	ProjectConfig ProjectInitConfig
	// ServiceConfig 服务配置
	serviceConfig ServiceYamlConfig
)

var configOnce sync.Once

// NewProjectConfig 创建项目配置
// port: 启动的端口，runmode 启动的模式, 会自动匹配当前目录下的$runmode.yaml 配置文件
func NewProjectConfig() ProjectInitConfig {
	configOnce.Do(func() {
		flag.IntVar(&ProjectConfig.Port, "port", 8888, "port")
		flag.StringVar(&ProjectConfig.RunMode, "runmode", "dev", "run mode")

		flag.Parse()
		flag.Visit(flagVerify)
	})
	return ProjectConfig
}

func flagVerify(f *flag.Flag) {
	fValueStr := f.Value.String()
	switch f.Name {
	case "logging":
		loggingMap := map[string]int{"debug": 1, "info": 1, "warning": 1, "error": 1, "fatal": 1}
		if _, ok := loggingMap[fValueStr]; !ok {
			panic(fmt.Sprintf("logging param error: %s ", fValueStr))
		}
	case "port":
		portValue, err := strconv.Atoi(fValueStr)
		if err != nil {
			panic(fmt.Sprintf("port param error: %d ", portValue))
		}
		if portValue > 65535 || portValue < 1024 {
			panic(fmt.Sprintf("port param error: %d ", portValue))
		}
	case "runmode":
		// modeMap := map[string]int{"dev": 1, "gray": 1, "prod": 1, "sandbox": 1}
		// if _, ok := modeMap[fValueStr]; !ok {
		// 	panic(fmt.Sprintf("runmode param error: %s ", fValueStr))
		// }
	}
}

// ServiceYamlConfig 服务配置器
type ServiceYamlConfig struct {
	ConfigOnce sync.Once
	*config.Config
}

// InitServiceConfigYaml 初始化配置
// 将yaml 信息初始化为config 对象
func InitServiceConfigYaml(yamlString string) {
	serviceConfig.ConfigOnce.Do(func() {
		var err error
		serviceConfig.Config, err = config.ParseYaml(yamlString)
		if err != nil {
			panic(fmt.Sprintf("can not load config file: %s", yamlString))
		}
	})
}

// InitServiceConfig load yaml to local
// 根据配置文件目录加载配置文件并初始化
func InitServiceConfig(configYaml string) {
	file, err := os.ReadFile(configYaml)
	if err != nil {
		panic(fmt.Sprintf("can not read config file: %s", configYaml))
	}
	yamlString := string(file)
	InitServiceConfigYaml(yamlString)
}

const (
	// DefaultConfigPath 默认配置文件路径
	DefaultConfigPath = "./config.yaml"
	// ConfigEnvKey 配置文件路径环境变量名
	ConfigEnvKey = "CONFIG"
)

// GetConfigPath 获取配置文件路径。
// 优先从环境变量 PROJECT_CONFIG 读取，如果未设置则返回默认路径。
func GetConfigPath() string {
	cfgPath := strings.TrimSpace(os.Getenv(ConfigEnvKey))
	if cfgPath == "" {
		return DefaultConfigPath
	}
	return cfgPath
}

// InitConfig 初始化配置文件。
// 从指定路径读取配置文件并初始化，如果文件不存在则返回错误。
func InitConfig(cfgPath string) error {
	if _, err := os.Stat(cfgPath); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("config file not found: %s. Please set %s environment variable", cfgPath, ConfigEnvKey)
		}
		return fmt.Errorf("failed to access config file %s: %w", cfgPath, err)
	}

	InitServiceConfig(cfgPath)
	return nil
}

// InitConfigFromEnv 从环境变量或默认路径初始化配置。
func InitConfigFromEnv() error {
	cfgPath := GetConfigPath()
	return InitConfig(cfgPath)
}

// YAMLConfigReader YAML 配置读取器接口，用于从 YAML 配置读取值。
type YAMLConfigReader interface {
	ReadInt(paths ...string) (int, error)
	ReadString(paths ...string) (string, error)
}

// NewYAMLConfigReader 创建 YAML 配置读取器，使用 config 包的 YAMLInt 和 YAMLString 函数。
func NewYAMLConfigReader() YAMLConfigReader {
	return &yamlConfigReader{}
}

// yamlConfigReader 实现 YAMLConfigReader 接口，使用 config 包的函数。
type yamlConfigReader struct{}

func (r *yamlConfigReader) ReadInt(paths ...string) (int, error) {
	return YAMLInt(paths...)
}

func (r *yamlConfigReader) ReadString(paths ...string) (string, error) {
	return YAMLString(paths...)
}

// func (syc *ServiceYamlConfig) getDBConfig(name string, DBType string) (*DBConfig, error) {

// 	configMap, err := syc.getConfigMap(name, DBType)
// 	if err != nil {
// 		return nil, err
// 	}

// 	if uri, ok := configMap["uri"]; ok {
// 		return &DBConfig{URI: uri.(string)}, nil
// 	}

// 	return nil, fmt.Errorf("uri is not found: %s,", name)

// }

func (syc *ServiceYamlConfig) getConfigMap(name string, DBType string) (map[string]any, error) {

	config, err := syc.Get(DBType)
	if err != nil {
		return nil, err
	}
	return config.Map(name)
}

func (syc *ServiceYamlConfig) getConfigString(name string, ConfigType string) (string, error) {

	config, err := syc.Get(ConfigType)
	if err != nil {
		return "", err
	}
	return config.String(name)
}

// Mysql 获取mysql 配置信息
func (syc *ServiceYamlConfig) mysql(mysqlName string) (*MysqlConfig, error) {

	mc := MysqlConfig{}
	conf, err := syc.getConfigMap(mysqlName, "mysql")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &mc)
	return &mc, nil
}

// Codis 获取Codis 配置信息
func (syc *ServiceYamlConfig) codis(codisName string) (*CodisConfig, error) {
	cc := CodisConfig{}
	conf, err := syc.getConfigMap(codisName, "codis")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &cc)
	return &cc, nil
}

// Mongo 获取Mongo 配置信息
func (syc *ServiceYamlConfig) mongo(mongoName string) (*MongoConfig, error) {
	mc := MongoConfig{}
	conf, err := syc.getConfigMap(mongoName, "mongo")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &mc)
	return &mc, nil
}

// RabbitMQ 获取rmq配置信息
func (syc *ServiceYamlConfig) rabbitMQ(rmqName string) (*RMQConfig, error) {
	rmq := RMQConfig{}
	conf, err := syc.getConfigMap(rmqName, "rabbitmq")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &rmq)
	return &rmq, nil
}

// URL 获取一个URL
func (syc *ServiceYamlConfig) url(urlName string) (string, error) {
	return syc.getConfigString(urlName, "url")
}

// ClickHouse 获取ClickHouse 配置信息
func (syc *ServiceYamlConfig) clickHouse(clickHouseName string) (*ClickHouseConfig, error) {

	mc := ClickHouseConfig{}
	conf, err := syc.getConfigMap(clickHouseName, "clickhouse")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &mc)
	return &mc, nil
}

// Bloomfilter 获取ClickHouse 配置信息
func (syc *ServiceYamlConfig) bloomfilter(name string) (*BloomFilterConfig, error) {

	bc := BloomFilterConfig{}
	conf, err := syc.getConfigMap(name, "bloomfilter")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &bc)
	return &bc, nil
}

// elasticsearch 获取elasticsearch 配置信息
func (syc *ServiceYamlConfig) elasticsearch(esName string) (*ElasticsearchConfig, error) {

	esc := ElasticsearchConfig{}
	conf, err := syc.getConfigMap(esName, "elasticsearch")
	if err != nil {
		return nil, err
	}
	structByReflect(conf, &esc)
	return &esc, nil
}

// 遍历struct并且自动进行赋值
func structByReflect(data map[string]any, inStructPtr any) {
	rType := reflect.TypeOf(inStructPtr)
	rVal := reflect.ValueOf(inStructPtr)
	if rType.Kind() == reflect.Ptr {
		// 传入的inStructPtr是指针，需要.Elem()取得指针指向的value
		rType = rType.Elem()
		rVal = rVal.Elem()
	} else {
		return
	}
	// 遍历结构体
	for i := 0; i < rType.NumField(); i++ {
		t := rType.Field(i)
		f := rVal.Field(i)
		// 得到tag中的字段名
		key := t.Tag.Get("key")
		if v, ok := data[key]; ok {
			// 检查是否需要类型转换
			dataType := reflect.TypeOf(v)
			structType := f.Type()
			if structType == dataType {
				f.Set(reflect.ValueOf(v))
			} else {
				if dataType.ConvertibleTo(structType) {
					// 转换类型
					f.Set(reflect.ValueOf(v).Convert(structType))
				}
			}
		}
	}
}
