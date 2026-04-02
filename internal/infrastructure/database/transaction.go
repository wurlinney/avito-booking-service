package database

import (
	"github.com/jmoiron/sqlx"

	trmsqlx "github.com/avito-tech/go-transaction-manager/drivers/sqlx/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
)

func NewTxManager(db *sqlx.DB) (*manager.Manager, *trmsqlx.CtxGetter) {
	txManager := manager.Must(trmsqlx.NewDefaultFactory(db))
	ctxGetter := trmsqlx.DefaultCtxGetter
	return txManager, ctxGetter
}
