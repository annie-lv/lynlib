package aqmongo

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// A Collection 数据表
type Collection struct {
	client *Client
	db     *Database
	name   string
}

// Name returns the name of the collection.
func (coll *Collection) Name() string {
	return coll.name
}

// Database returns the Database that was used to create the Collection.
func (coll *Collection) Database() *Database {
	return coll.db
}

// InsertOne 插入单个文档
func (coll *Collection) InsertOne(ctx context.Context, document any,
	opts ...*options.InsertOneOptions) (*mongo.InsertOneResult, error) {

	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}

	return client.Database(coll.db.name).Collection(coll.name).InsertOne(newContext(ctx), document, opts...)
}

// InsertMany 批量插入文档
func (coll *Collection) InsertMany(ctx context.Context, documents []any,
	opts ...*options.InsertManyOptions) (*mongo.InsertManyResult, error) {

	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).InsertMany(newContext(ctx), documents, opts...)
}

// DeleteOne 删除一个文档
func (coll *Collection) DeleteOne(ctx context.Context, filter any,
	opts ...*options.DeleteOptions) (*mongo.DeleteResult, error) {

	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).DeleteOne(newContext(ctx), filter, opts...)
}

// DeleteMany 批量删除文档
func (coll *Collection) DeleteMany(ctx context.Context, filter any,
	opts ...*options.DeleteOptions) (*mongo.DeleteResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).DeleteMany(newContext(ctx), filter, opts...)
}

// UpdateOne 更新一个文档
func (coll *Collection) UpdateOne(ctx context.Context, filter any, update any,
	opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).UpdateOne(newContext(ctx), filter, update, opts...)
}

// UpdateMany 批量更新文档
func (coll *Collection) UpdateMany(ctx context.Context, filter any, update any,
	opts ...*options.UpdateOptions) (*mongo.UpdateResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).UpdateMany(newContext(ctx), filter, update, opts...)
}

// ReplaceOne 替换单个文档
func (coll *Collection) ReplaceOne(ctx context.Context, filter any,
	replacement any, opts ...*options.ReplaceOptions) (*mongo.UpdateResult, error) {

	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).ReplaceOne(newContext(ctx), filter, replacement, opts...)
}

// Aggregate 聚合分析
func (coll *Collection) Aggregate(ctx context.Context, pipeline any,
	opts ...*options.AggregateOptions) (*mongo.Cursor, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).Aggregate(newContext(ctx), pipeline, opts...)
}

// CountDocuments 查询文档数量
func (coll *Collection) CountDocuments(ctx context.Context, filter any,
	opts ...*options.CountOptions) (int64, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return 0, err
	}
	return client.Database(coll.db.name).Collection(coll.name).CountDocuments(newContext(ctx), filter, opts...)
}

// EstimatedDocumentCount 查询文档书
func (coll *Collection) EstimatedDocumentCount(ctx context.Context,
	opts ...*options.EstimatedDocumentCountOptions) (int64, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return 0, err
	}
	return client.Database(coll.db.name).Collection(coll.name).EstimatedDocumentCount(newContext(ctx), opts...)
}

// Distinct executes a distinct command to find the unique values for a specified field in the collection.
func (coll *Collection) Distinct(ctx context.Context, fieldName string, filter any,
	opts ...*options.DistinctOptions) ([]any, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).Distinct(newContext(ctx), fieldName, filter, opts...)
}

// Find 查询
func (coll *Collection) Find(ctx context.Context, filter any,
	opts ...*options.FindOptions) (*mongo.Cursor, error) {

	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).Find(newContext(ctx), filter, opts...)
}

// FindOne 查询单个文档
func (coll *Collection) FindOne(ctx context.Context, filter any,
	opts ...*options.FindOneOptions) (*mongo.SingleResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	res := client.Database(coll.db.name).Collection(coll.name).FindOne(newContext(ctx), filter, opts...)
	return res, res.Err()
}

// FindOneAndDelete 删除并返回文档
func (coll *Collection) FindOneAndDelete(ctx context.Context, filter any,
	opts ...*options.FindOneAndDeleteOptions) (*mongo.SingleResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	res := client.Database(coll.db.name).Collection(coll.name).FindOneAndDelete(newContext(ctx), filter, opts...)
	return res, res.Err()
}

// FindOneAndReplace 查找并替换文档, 返回替换前的文档
func (coll *Collection) FindOneAndReplace(ctx context.Context, filter any,
	replacement any, opts ...*options.FindOneAndReplaceOptions) (*mongo.SingleResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	res := client.Database(coll.db.name).Collection(coll.name).FindOneAndReplace(newContext(ctx), filter, replacement, opts...)
	return res, res.Err()
}

// FindOneAndUpdate 查找并更新文档, 返回更新前的文档
func (coll *Collection) FindOneAndUpdate(ctx context.Context, filter any,
	update any, opts ...*options.FindOneAndUpdateOptions) (*mongo.SingleResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	res := client.Database(coll.db.name).Collection(coll.name).FindOneAndUpdate(newContext(ctx), filter, update, opts...)
	return res, res.Err()
}

// BulkWrite 批量写入
func (coll *Collection) BulkWrite(ctx context.Context, models []mongo.WriteModel,
	opts ...*options.BulkWriteOptions) (*mongo.BulkWriteResult, error) {
	client, err := coll.client.getClient()
	if err != nil {
		return nil, err
	}
	return client.Database(coll.db.name).Collection(coll.name).BulkWrite(newContext(ctx), models, opts...)
}

// Drop 删除数据库
func (coll *Collection) Drop(ctx context.Context) error {

	client, err := coll.client.getClient()
	if err != nil {
		return err
	}
	return client.Database(coll.db.name).Collection(coll.name).Drop(newContext(ctx))
}
