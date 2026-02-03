package aqmongo

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

// A Client mongo客户端
type Client struct {
	baseURI       string
	mClient       *mongoClient
	defaultDBName string
}

func (c *Client) getClient() (*mongo.Client, error) {
	if c.mClient == nil {
		return nil, fmt.Errorf("mongo client is not initialized")
	}

	baseClient, err := c.mClient.getClient()
	if err != nil {
		return nil, err
	}
	return baseClient, nil
}

// Database 数据库
func (c *Client) Database(name string) *Database {
	return &Database{client: c, name: name}
}

// Default  直接使用连接上的数据库
func (c *Client) Default() *Database {
	return &Database{client: c, name: c.defaultDBName}
}

// Ping 执行ping 命令
func (c *Client) Ping(ctx context.Context, rp *readpref.ReadPref) error {

	db := c.Database("admin")
	_, err := db.RunCommand(newContext(ctx), bson.M{"ping": 1}, options.RunCmd().SetReadPreference(rp))
	return err
}

// Close 关闭客户端连接
func (c *Client) Close(ctx context.Context) error {
	if c.mClient == nil {
		return nil
	}
	client, err := c.mClient.getClient()
	if err != nil {
		return err
	}
	return client.Disconnect(ctx)
}

// NewClient 创建一个客户端
func NewClient(URI string) (*Client, error) {
	client := &Client{
		baseURI: URI,
	}

	mClient, err := newMongoClient(URI)
	if err == nil {
		client.mClient = mClient
	}
	u, err := url.Parse(URI)

	if err == nil {
		path := strings.Split(u.Path, "/")
		client.defaultDBName = path[len(path)-1]
	}

	return client, err
}
