package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"payment-service/repository/model"
)

// CreateTransactionHistory will create new transaction
func (pg *pgRepo) CreateTransactionHistory(ctx context.Context, tx *sqlx.Tx, tr model.TransactionHistory) bool {
	q :=
		`INSERT INTO transaction_history
			(id, wallet_id, available_balance, ledger_balance, change_value, exchange_type, description, payer, payee)
		VALUES
			(:id, :wallet_id, :available_balance, :ledger_balance, :change_value, :exchange_type, :description, :payer, :payee)`
	log.Args("Create transaction", tr)

	var rs sql.Result
	var err error
	if tx != nil {
		rs, err = tx.NamedExecContext(ctx, q, tr)
	} else {
		rs, err = pg.DB.NamedExecContext(ctx, q, tr)
	}

	if err != nil {
		log.Args("Fail! UpdateOrderWhenConfirm", tr)
		log.Error(err)
		return false
	}

	if n, _ := rs.RowsAffected(); n == 0 {
		log.Warnf("Fail! CreateTransaction: %+v", tr)
		return false
	}
	return true
}
