// Package zymysql mysql 模块封装
package aqmysql

import (
	"context"
	"database/sql"
	"fmt"

	"gorm.io/gorm"
)

// Mysql 对象
type Mysql struct {
	tx           *gorm.DB
	Error        error
	RowsAffected int64
	client       *mysqlClient
}

// OpenMysql 创建一个Mysql
func OpenMysql(uri string) *Mysql {
	Mysql := &Mysql{tx: nil, Error: nil, RowsAffected: int64(0)}
	client := newMysqlClient(uri)
	Mysql.client = client
	return Mysql
}

// Migrator returns migrator
func (m *Mysql) Migrator() (gorm.Migrator, error) {
	db, err := m.getDB()
	if err != nil {
		return nil, err
	}
	return db.Dialector.Migrator(db.Session(&gorm.Session{})), err
}

// AutoMigrate run auto migration for given models
func (m *Mysql) AutoMigrate(dst ...any) error {
	db, err := m.getDB()
	if err != nil {
		return err
	}
	return db.Migrator().AutoMigrate(dst...)
}

// WithContext 采用一个Context, 当前项目为必须使用该方式
func (m *Mysql) WithContext(ctx context.Context) *Mysql {
	db, _, err := m.client.GetDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	Mysql := m.warpMysql(db.WithContext(ctx))
	return Mysql
}

func (m *Mysql) getDB() (*gorm.DB, error) {

	if m.tx == nil {
		if m.Error != nil {
			return m.tx, m.Error
		}
		return m.tx, ErrNotWithContext
	}
	return m.tx, nil

}

func (m *Mysql) warpMysql(db *gorm.DB) *Mysql {

	newMysql := &Mysql{tx: db, Error: nil, RowsAffected: int64(0), client: m.client}
	if db != nil {
		newMysql.Error = db.Error
		newMysql.RowsAffected = db.RowsAffected
	}
	// if m.Error == nil {
	// 	newMysql.Error = db.Error
	// } else if m.Error != nil {
	// 	db.Error = fmt.Errorf("%v; %w", db.Error, db.Error)
	// }
	return newMysql

}

func (m *Mysql) warpErrorMysql(err error) *Mysql {
	var newErr error
	if m.Error == nil {
		newErr = err
	} else {
		newErr = fmt.Errorf("%v; %w", m.Error, err)
	}
	return &Mysql{tx: nil, Error: newErr, RowsAffected: int64(0), client: m.client}

}

// Session 创要一个新的session
func (m *Mysql) Session(config *gorm.Session) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Session(config))
}

// Create 创建
func (m *Mysql) Create(value any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Create(value))
}

// Save update value in database, if the value doesn't have primary key, will insert it
func (m *Mysql) Save(value any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Save(value))
}

// First Take return a record that match given conditions, the order will depend on the database implementation
func (m *Mysql) First(dest any, conds ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.First(dest, conds...))

}

// Last find last record that match given conditions, order by primary key
func (m *Mysql) Last(dest any, conds ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Last(dest, conds...))

}

// Find find records that match given conditions
func (m *Mysql) Find(dest any, conds ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Find(dest, conds...))
}

// AddError add error to db
func (m *Mysql) AddError(err error) {
	if m.Error == nil {
		m.Error = err
	} else if err != nil {
		m.Error = fmt.Errorf("%v; %w", m.Error, err)
	}
}

// FindInBatches find records in batches
func (m *Mysql) FindInBatches(dest any, batchSize int, fc func(tx *Mysql, batch int) error) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	// x := db.FindInBatches(dest, batchSize, fc)

	tx = m.Session(&gorm.Session{})
	rowsAffected := int64(0)
	batch := 0

	for {
		result := tx.Limit(batchSize).Offset(batch * batchSize).Find(dest)
		rowsAffected += result.RowsAffected
		batch++

		if result.Error == nil && result.RowsAffected != 0 {
			tx.AddError(fc(m.warpMysql(db), batch))
		}

		if tx.Error != nil || int(result.RowsAffected) < batchSize {
			break
		}
	}

	tx.RowsAffected = rowsAffected
	return
	// return &MysqlDB{x}
}

// FirstOrInit 查找或者初始化一个新实例，数据库不增加记录
func (m *Mysql) FirstOrInit(dest any, conds ...any) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.FirstOrInit(dest, conds...))
}

// FirstOrCreate 查找或者初始化一个新实例，数据库增加记录
func (m *Mysql) FirstOrCreate(dest any, conds ...any) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.FirstOrCreate(dest, conds...))
}

// Update update attributes with callbacks, refer: https://gorm.io/docs/update.html#Update-Changed-Fields
func (m *Mysql) Update(column string, value any) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Update(column, value))

}

// Updates update attributes with callbacks, refer: https://gorm.io/docs/update.html#Update-Changed-Fields
func (m *Mysql) Updates(values any) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Updates(values))

}

// UpdateColumn UpdateColumn
func (m *Mysql) UpdateColumn(column string, value any) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.UpdateColumn(column, value))

}

// UpdateColumns UpdateColumns
func (m *Mysql) UpdateColumns(values any) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.UpdateColumns(values))
}

// Delete delete value match given conditions, if the value has primary key, then will including the primary key as condition
func (m *Mysql) Delete(value any, conds ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Delete(value, conds...))

}

// Count 获取行数
func (m *Mysql) Count(count *int64) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Count(count))
}

// Row 获取单个行结果
func (m *Mysql) Row() *sql.Row {
	db, err := m.getDB()
	if err != nil {
		return nil
	}
	return db.Row()
}

// Rows 获取多个行结果
func (m *Mysql) Rows() (*sql.Rows, error) {
	db, err := m.getDB()
	if err != nil {
		return nil, err
	}
	return db.Rows()
}

// Scan 遍历
func (m *Mysql) Scan(dest any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Scan(dest))
}

// Pluck used to query single column from a model as a map
//
//	var ages []int64
//	db.Find(&users).Pluck("age", &ages)
func (m *Mysql) Pluck(column string, dest any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Pluck(column, dest))

}

// ScanRows 遍历行
func (m *Mysql) ScanRows(rows *sql.Rows, dest any) error {
	db, err := m.getDB()
	if err != nil {
		return err
	}
	return db.ScanRows(rows, dest)
}

// // Transaction 事务, 暂时不支持嵌套事务
// func (m *Mysql) Transaction(fc func(tx *Mysql) error, opts ...*sql.TxOptions) (err error) {

// 	panicked := true
// 	// if committer, ok := m.tx.Statement.ConnPool.(gorm.TxCommitter); ok && committer != nil {
// 	// 	// nested transaction
// 	// 	m.SavePoint(fmt.Sprintf("sp%p", fc))
// 	// 	defer func() {
// 	// 		// Make sure to rollback when panic, Block error or Commit error
// 	// 		if panicked || err != nil {
// 	// 			m.tx.RollbackTo(fmt.Sprintf("sp%p", fc))
// 	// 		}
// 	// 	}()

// 	// 	err = fc(tx.Session(&Session{WithConditions: true}))
// 	// } else {
// 	tx := m.Begin(opts...)
// 	defer func() {
// 		// Make sure to rollback when panic, Block error or Commit error
// 		if panicked || err != nil {
// 			tx.Rollback()
// 		}
// 	}()
// 	err = fc(tx)

// 	if err == nil {
// 		err = tx.Commit().Error
// 	}
// 	// }
// 	panicked = false
// 	return
// }

// Begin 启动一个事务
func (m *Mysql) Begin(opts ...*sql.TxOptions) (tx *Mysql) {
	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Begin(opts...))
}

// Commit commit a transaction
func (m *Mysql) Commit() *Mysql {

	m.tx.Commit()
	return m
}

// Rollback 回滚事务
func (m *Mysql) Rollback() *Mysql {
	return m.warpMysql(m.tx.Rollback())

}

// SavePoint 设置事务点
func (m *Mysql) SavePoint(name string) *Mysql {

	return m.warpMysql(m.tx.SavePoint(name))
}

// RollbackTo 回滚事务到事务点
func (m *Mysql) RollbackTo(name string) *Mysql {

	return m.warpMysql(m.tx.RollbackTo(name))
}

// Exec 执行sql
func (m *Mysql) Exec(sql string, values ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpErrorMysql(err)
	}
	return m.warpMysql(db.Exec(sql, values...))
}
