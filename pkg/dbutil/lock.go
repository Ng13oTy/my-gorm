package dbutil

import (
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// WithLock 为 tx 附加 SELECT ... FOR UPDATE 行锁，返回新的 *gorm.DB 继续链式调用。
// 用法：dbutil.WithLock(tx).First(&order, id)
func WithUpdateLock(tx *gorm.DB) *gorm.DB {
	return tx.Clauses(clause.Locking{Strength: "UPDATE"})
}
