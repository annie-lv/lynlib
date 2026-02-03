package config

import (
	"errors"

	"github.com/olebedev/config"
)

func nodeConf(paths ...string) (*config.Config, error) {
	if len(paths) == 0 {
		return nil, errors.New("path not found")
	}
	if serviceConfig.Config == nil {
		return nil, errors.New("config is not init")
	}
	if len(paths) == 1 {
		return serviceConfig.Config, nil
	}
	child, err := serviceConfig.Get(paths[0])
	if err != nil {
		return nil, err
	}
	if len(paths) > 1 {
		for _, path := range paths[1 : len(paths)-1] {
			child, err = child.Get(path)
			if err != nil {
				return nil, err
			}
		}
	}
	return child, nil
}

// YAMLString 获取一个字符串
func YAMLString(paths ...string) (string, error) {
	conf, err := nodeConf(paths...)
	if err != nil {
		return "", err
	}
	return conf.String(paths[len(paths)-1])
}

// YAMLInt 获取一个int
func YAMLInt(paths ...string) (int, error) {
	conf, err := nodeConf(paths...)
	if err != nil {
		return 0, err
	}
	return conf.Int(paths[len(paths)-1])
}

// YAMLInt64 获取一个int64
func YAMLInt64(paths ...string) (int64, error) {
	value, err := YAMLInt(paths...)
	if err != nil {
		return 0, err
	}
	return int64(value), nil
}

// YAMLList 获取一个列表
func YAMLList(paths ...string) ([]any, error) {
	conf, err := nodeConf(paths...)
	if err != nil {
		return nil, err
	}
	return conf.List(paths[len(paths)-1])
}

// YAMLMap 获取一个map
func YAMLMap(paths ...string) (map[string]any, error) {
	conf, err := nodeConf(paths...)
	if err != nil {
		return nil, err
	}
	return conf.Map(paths[len(paths)-1])
}

// YAMLFloat64 获取一个Float64
func YAMLFloat64(paths ...string) (float64, error) {
	conf, err := nodeConf(paths...)
	if err != nil {
		return 0.0, err
	}
	return conf.Float64(paths[len(paths)-1])
}

// YAMLURL 获取一个url
func YAMLURL(path string) (string, error) {
	return serviceConfig.url(path)
}

// YAMLMysql 获取mysql 配置信息
func YAMLMysql(name string) (*MysqlConfig, error) {
	return serviceConfig.mysql(name)
}

// YAMLCodis 获取Codis 配置信息
func YAMLCodis(name string) (*CodisConfig, error) {
	return serviceConfig.codis(name)
}

// YAMLMongo 获取Mongo 配置信息
func YAMLMongo(name string) (*MongoConfig, error) {
	return serviceConfig.mongo(name)
}

// YAMLRabbitMQ 获取rmq配置信息
func YAMLRabbitMQ(name string) (*RMQConfig, error) {
	return serviceConfig.rabbitMQ(name)
}

// YAMLClickHouse 获取ClickHouse 配置信息
func YAMLClickHouse(name string) (*ClickHouseConfig, error) {
	return serviceConfig.clickHouse(name)
}

// YAMLKafkaTopic 获取topic
func YAMLKafkaTopic(name string) (string, error) {
	return YAMLString("kafka_topic", name)
}

// YAMLBloomfilter 获取Bloomfilter 配置信息
func YAMLBloomfilter(name string) (*BloomFilterConfig, error) {
	return serviceConfig.bloomfilter(name)
}

// YAMLElasticsearch 获取 elasticsearch 配置信息
func YAMLElasticsearch(name string) (*ElasticsearchConfig, error) {
	return serviceConfig.elasticsearch(name)
}
