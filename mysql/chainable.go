package aqmysql

import (
	"gorm.io/gorm/clause"
)

// Model 创建一个Model
func (m *Mysql) Model(value any) *Mysql {

	db, err := m.getDB()
	if err != nil {

		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Model(value))
}

// Clauses Add clauses
func (m *Mysql) Clauses(conds ...clause.Expression) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Clauses(conds...))
}

// Table 设置采用的表
func (m *Mysql) Table(name string, args ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	newArgs := make([]any, len(args))
	for index, arg := range args {
		if ck, ok := arg.(*Mysql); ok {
			if db, err := ck.getDB(); err == nil {
				newArgs[index] = db
				continue
			}
		}
		newArgs[index] = arg
	}
	return m.warpMysql(db.Table(name, newArgs...))
}

// Distinct specify distinct fields that you want querying
func (m *Mysql) Distinct(args ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Distinct(args...))
}

// Select specify fields that you want when querying, creating, updating
func (m *Mysql) Select(query any, args ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Select(query, args...))
}

// Omit specify fields that you want to ignore when creating, updating and querying
func (m *Mysql) Omit(columns ...string) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Omit(columns...))
}

// Where add conditions
func (m *Mysql) Where(query any, args ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}

	newArgs := make([]any, len(args))
	for index, arg := range args {
		if ck, ok := arg.(*Mysql); ok {
			if db, err := ck.getDB(); err == nil {
				newArgs[index] = db
				continue
			}
		}
		newArgs[index] = arg
	}
	return m.warpMysql(db.Where(query, newArgs...))
}

// Not add NOT conditions
func (m *Mysql) Not(query any, args ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Not(query, args...))
}

// Or add OR conditions
func (m *Mysql) Or(query any, args ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Or(query, args...))
}

// Joins specify Joins conditions
//
//	db.Joins("Account").Find(&user)
//	db.Joins("JOIN emails ON emails.user_id = users.id AND emails.email = ?", "jinzhu@example.org").Find(&user)
func (m *Mysql) Joins(query string, args ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	newArgs := make([]any, len(args))
	for index, arg := range args {
		if ck, ok := arg.(*Mysql); ok {
			if db, err := ck.getDB(); err == nil {
				newArgs[index] = db
				continue
			}
		}
		newArgs[index] = arg
	}
	return m.warpMysql(db.Joins(query, newArgs...))
}

// Group specify the group method on the find
func (m *Mysql) Group(name string) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Group(name))
}

// Having specify HAVING conditions for GROUP BY
func (m *Mysql) Having(query any, args ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Having(query, args...))
}

// Order specify order when retrieve records from database
//
//	db.Order("name DESC")
//	db.Order(clause.OrderByColumn{Column: clause.Column{Name: "name"}, Desc: true})
func (m *Mysql) Order(value any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Order(value))
}

// Limit specify the number of records to be retrieved
func (m *Mysql) Limit(limit int) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Limit(limit))
}

// Offset specify the number of records to skip before starting to return the records
func (m *Mysql) Offset(offset int) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Offset(offset))
}

// Scopes pass current database connection to arguments `func(DB) DB`, which could be used to add conditions dynamically
//
//	func AmountGreaterThan1000(db *gorm.DB) *gorm.DB {
//	    return db.Where("amount > ?", 1000)
//	}
//
//	func OrderStatus(status []string) func (db *gorm.DB) *gorm.DB {
//	    return func (db *gorm.DB) *gorm.DB {
//	        return db.Scopes(AmountGreaterThan1000).Where("status in (?)", status)
//	    }
//	}
//
//	db.Scopes(AmountGreaterThan1000, OrderStatus([]string{"paid", "shipped"})).Find(&orders)
func (m *Mysql) Scopes(funcs ...func(*Mysql) *Mysql) *Mysql {
	for _, f := range funcs {
		m = f(m)
	}
	return m
}

// Preload preload associations with given conditions
//
//	db.Preload("Orders", "state NOT IN (?)", "cancelled").Find(&users)
func (m *Mysql) Preload(query string, args ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Preload(query, args...))
}

// Attrs Attrs
func (m *Mysql) Attrs(attrs ...any) *Mysql {

	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Attrs(attrs))
}

// Assign Assign
func (m *Mysql) Assign(attrs ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Assign(attrs))
}

// Unscoped 无范围设置
func (m *Mysql) Unscoped() *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Unscoped())
}

// Raw 执行sql
func (m *Mysql) Raw(sql string, values ...any) *Mysql {
	db, err := m.getDB()
	if err != nil {
		return m.warpMysql(db).warpErrorMysql(err)
	}
	return m.warpMysql(db.Raw(sql, values...))
}
