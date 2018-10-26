package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"context"
	"database/sql"
	"fmt"
	"github.com/fatih/structs"
	"github.com/jmoiron/sqlx"
	"payment-service/model/enum"
	"payment-service/model/req"
	"payment-service/repository/model"
)

// CreateTransactionHistory will create new transaction
func (pg *pgRepo) CreateTransactionHistory(ctx context.Context, tx *sqlx.Tx, tr model.TransactionHistory) bool {
	q :=
		`INSERT INTO transaction_history(
			id, wallet_id, shipper_id, driver_id, order_id, receipt_id, 
			available_balance, ledger_balance, change_value, transaction_type, description, payer, payee, request_info, documents)
		VALUES(
			:id, :wallet_id, :shipper_id, :driver_id, :order_id, :receipt_id, 
			:available_balance, :ledger_balance, :change_value, :transaction_type, :description, :payer, :payee, :request_info, :documents)`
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

// GetTransHistoriesOfUser gets transaction histories by user id and role
func (pg *pgRepo) GetTransHistoriesOfUser(ctx context.Context, usID string, role cmEnum.UserRole, paramsReq req.FilterParams) (rs []*model.TransactionHistory, getErr bool) {
	args := structs.Map(paramsReq)
	args["except_statuses"] = []int{enum.SysTransactionStatus.Int()}
	args["user_id"] = usID

	q :=
		`SELECT * 
		FROM transaction_history 
		WHERE %s AND
			transaction_type NOT IN (:except_statuses)
		ORDER BY %s
		OFFSET :page
      	LIMIT :page_size`
	log.Args("Get transaction histories of user", args)

	whereConditions := ""
	switch role {
	case cmEnum.DriverRole:
		whereConditions += "driver_id=:user_id "
	case cmEnum.ShipperRole:
		whereConditions += "shipper_id=:user_id "
	default:
		return nil, true
	}

	// Where Condition
	if paramsReq.StartDate != nil {
		whereConditions += "AND created_at >= :start_date "
	}
	if paramsReq.EndDate != nil {
		whereConditions += "AND created_at <= :end_date "
	}

	// Order by condition
	orderByConditions := paramsReq.SortBy + " " + paramsReq.SortType

	q = fmt.Sprintf(q, whereConditions, orderByConditions)

	log.Infof("---- %s", q)

	// Prepare query
	query, argsTemp, err := sqlx.Named(q, args)
	if err != nil {
		log.Error("Named Error: ", err)
		return nil, true
	}
	query, argsTemp, err = sqlx.In(query, argsTemp...)
	if err != nil {
		log.Error("SQLX.In() get Error: ", err)
		return nil, true
	}
	query = pg.DB.Rebind(query)

	// Select data
	tsHises := []*model.TransactionHistory{}
	err = pg.DB.SelectContext(ctx, &tsHises, query, argsTemp...)
	if len(tsHises) == 0 && err != nil {
		log.Error("Select GetTransHistoriesOfUser Error: ", err)
		return nil, true
	}
	if len(tsHises) > 0 {
		return tsHises, false
	}
	return nil, false
}

// GetTopupTransHistoriesByFilter gets transaction histories by filter
func (pg *pgRepo) GetTopupTransHistoriesByFilter(ctx context.Context, paramsReq req.FilterParams) (rs []*model.TopupTransactionHistory, getErr bool) {
	args := structs.Map(paramsReq)
	args["statuses"] = []int{
		enum.TopupTransactionStatus.Int(),
	}

	q :=
		`SELECT payee->'payee'->>'user_id' payee_id, 
       			payer->'payer'->>'user_id' payer_id, 
       			payer->'payer'->>'user_name' payer_name, 
       			documents, change_value, created_at
		FROM transaction_history 
		WHERE transaction_type IN (:statuses) %s
		ORDER BY %s
		OFFSET :page
      	LIMIT :page_size`
	log.Args("Get transaction histories of user", args)

	// Where Condition
	whereConditions := ""
	if paramsReq.StartDate != nil {
		whereConditions += "AND created_at >= :start_date "
	}
	if paramsReq.EndDate != nil {
		whereConditions += "AND created_at <= :end_date "
	}

	// Order by condition
	orderByConditions := paramsReq.SortBy + " " + paramsReq.SortType

	q = fmt.Sprintf(q, whereConditions, orderByConditions)

	// Prepare query
	query, argsTemp, err := sqlx.Named(q, args)
	if err != nil {
		log.Error("Named Error: ", err)
		return nil, true
	}
	query, argsTemp, err = sqlx.In(query, argsTemp...)
	if err != nil {
		log.Error("SQLX.In() get Error: ", err)
		return nil, true
	}
	query = pg.DB.Rebind(query)

	// Select data
	tsHises := []*model.TopupTransactionHistory{}
	err = pg.DB.SelectContext(ctx, &tsHises, query, argsTemp...)
	if len(tsHises) == 0 && err != nil {
		log.Error("Select GetTopupTransHistoriesByFilter Error: ", err)
		return nil, true
	}
	if len(tsHises) > 0 {
		return tsHises, false
	}
	return nil, false
}
