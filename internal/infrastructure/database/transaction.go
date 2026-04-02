package database

import (
	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/jmoiron/sqlx"
)

// NewTxManager создаёт менеджер транзакций.
// Репозитории вызывают getter.DefaultTrOrDB(ctx, db), если в контексте есть активная транзакция, запрос выполнится в ней, иначе напрямую в db.
func NewTxManager(db *sqlx.DB) (*manager.Manager, *trmsqlx.CtxGetter) {
	txManager := manager.Must(trmsqlx.NewDefaultFactory(db))
	ctxGetter := trmsqlx.DefaultCtxGetter
	return txManager, ctxGetter
}
