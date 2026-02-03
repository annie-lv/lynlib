package aqmongo

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// A Database 数据库对象
type Database struct {
	client *Client
	name   string
}

// Name returns the name of the database.
func (db *Database) Name() string {
	return db.name
}

// Collection 创建一个Collection
func (db *Database) Collection(name string) *Collection {
	return &Collection{
		client: db.client,
		db:     db,
		name:   name,
	}
}

// Aggregate executes an aggregate command the database.
func (db *Database) Aggregate(ctx context.Context, pipeline any,
	opts ...*options.AggregateOptions) (*mongo.Cursor, error) {
	client, err := db.client.getClient()
	if err != nil {
		return nil, err
	}

	return client.Database(db.name).Aggregate(newContext(ctx), pipeline, opts...)
}

// RunCommand 在数据库上直接执行命名了
func (db *Database) RunCommand(ctx context.Context, runCommand any, opts ...*options.RunCmdOptions) (*mongo.SingleResult, error) {

	client, err := db.client.getClient()
	if err != nil {
		return nil, err
	}

	res := client.Database(db.name).RunCommand(newContext(ctx), runCommand, opts...)
	return res, res.Err()
}

// Drop 删除数据库
func (db *Database) Drop(ctx context.Context) error {

	client, err := db.client.getClient()
	if err != nil {
		return err
	}

	return client.Database(db.name).Drop(newContext(ctx))
}
