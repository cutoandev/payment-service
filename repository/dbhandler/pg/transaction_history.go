package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"payment-service/model/enum"
	"payment-service/repository/model"
)

// CreateTransactionHistory will create new transaction
func (pg *pgRepo) CreateTransactionHistory(ctx context.Context, tx *sqlx.Tx, tr model.TransactionHistory) bool {
	q :=
		`INSERT INTO transaction_history(
			id, wallet_id, shipper_id, driver_id, order_id, receipt_id, 
			available_balance, ledger_balance, change_value, transaction_type, description, payer, payee, request_info)
		VALUES(
			:id, :wallet_id, :shipper_id, :driver_id, :order_id, :receipt_id, 
			:available_balance, :ledger_balance, :change_value, :transaction_type, :description, :payer, :payee, :request_info)`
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

// GetTranHistoryByReceiptIDAndTranType gets transaction history by order_id and transaction_type
func (pg *pgRepo) GetTranHistoryByReceiptIDAndTranType(ctx context.Context, rcID string, exType enum.TransactionStatus) (rs *model.TransactionHistory, getErr bool) {
	args := map[string]interface{}{
		"receipt_id":       rcID,
		"transaction_type": exType.Int(),
	}
	q :=
		`SELECT * 
		FROM transaction_history 
		WHERE 
			receipt_id = :receipt_id AND 
			transaction_type = :transaction_type
		LIMIT 1`
	log.Args("Get transaction history", args)

	nstmt, err := pg.DB.PrepareNamed(q)
	if err != nil {
		log.Error("PrepareNamed Error: ", err)
		return nil, true
	}

	tsHs := []*model.TransactionHistory{}
	err = nstmt.SelectContext(ctx, &tsHs, args)
	if err != nil {
		log.Error("GetTransactionHistoryByOrderIDWithExType! Error: ", err)
		return nil, true
	}
	if len(tsHs) > 0 {
		return tsHs[0], false
	}
	return nil, false
}
