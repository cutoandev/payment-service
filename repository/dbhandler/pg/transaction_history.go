package pg

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/log"
  "database/sql"
  "fmt"
  "github.com/fatih/structs"
  "github.com/jmoiron/sqlx"
  "payment-service/model/enum"
  "payment-service/model/req"
  "payment-service/repository/model"
)

// CreateTransactionHistory will create new transaction
func (pg *pgRepo) CreateTransactionHistory(c *cmContext.CustomContext, tx *sqlx.Tx, tr model.TransactionHistory) bool {
  q :=
    `INSERT INTO transaction_history(
			id, wallet_id, shipper_id, driver_id, order_id, receipt_id, payment_type,
			available_balance, ledger_balance, change_value, transaction_type, description, payer, payee, request_info, documents)
		VALUES(
			:id, :wallet_id, :shipper_id, :driver_id, :order_id, :receipt_id, :payment_type,
			:available_balance, :ledger_balance, :change_value, :transaction_type, :description, :payer, :payee, :request_info, :documents)`
  log.ArgsCtx(c, "Create transaction history", tr)

  var rs sql.Result
  var err error
  if tx != nil {
    rs, err = tx.NamedExecContext(c.GetContext(), q, tr)
  } else {
    rs, err = pg.DB.NamedExecContext(c.GetContext(), q, tr)
  }

  if err != nil {
    log.WarnfCtx(c, "Fail! Create transaction history with data: %+v", tr)
    log.ErrorCtx(c, err)
    return false
  }

  if n, _ := rs.RowsAffected(); n == 0 {
    log.WarnfCtx(c, "Fail! Create transaction history with data: %+v", tr)
    return false
  }
  return true
}

// GetTranHistoryByReceiptIDAndTranType gets transaction history by order_id and transaction_type
func (pg *pgRepo) GetTranHistoryByReceiptIDAndTranType(c *cmContext.CustomContext, rcID string, exType enum.TransactionType) (rs *model.TransactionHistory, getErr bool) {
  args := map[string]interface{}{
    "receipt_id":       rcID,
    "transaction_type": exType.Str(),
  }
  q :=
    `SELECT * 
		FROM transaction_history 
		WHERE 
			receipt_id = :receipt_id AND 
			transaction_type = :transaction_type
		LIMIT 1`
  log.ArgsCtx(c, "Get transaction history by receipt id and transaction type", args)

  nstmt, err := pg.DB.PrepareNamed(q)
  if err != nil {
    log.ErrorCtx(c, "PrepareNamed Error: ", err)
    return nil, true
  }

  tsHs := []*model.TransactionHistory{}
  err = nstmt.SelectContext(c.GetContext(), &tsHs, args)
  if err != nil {
    log.ErrorCtx(c, "GetTransactionHistoryByOrderIDWithExType! Error: ", err)
    return nil, true
  }
  if len(tsHs) > 0 {
    return tsHs[0], false
  }
  return nil, false
}

// GetTransHistoriesOfUser gets transaction histories by user id and role
func (pg *pgRepo) GetTransHistoriesOfUser(c *cmContext.CustomContext, usID string, paramsReq req.FilterParams) (rs []*model.TransactionHistory, getErr bool) {
  args := structs.Map(paramsReq)
  args["page"] = paramsReq.Page * paramsReq.PageSize
  args["except_statuses"] = []string{enum.SysTransactionStatus.Str()}
  args["user_id"] = usID

  q :=
    `SELECT * 
		FROM transaction_history 
		WHERE %s AND
			transaction_type NOT IN (:except_statuses)
		ORDER BY %s
		OFFSET :page
      	LIMIT :page_size`
  log.ArgsCtx(c, "Get transaction histories of user", args)

  // Where Condition
  whereConditions := "(payee->'payee'->>'user_id'=:user_id OR payer->'payer'->>'user_id'=:user_id)"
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
    log.ErrorCtx(c, "Named Error: ", err)
    return nil, true
  }
  query, argsTemp, err = sqlx.In(query, argsTemp...)
  if err != nil {
    log.ErrorCtx(c, "SQLX.In() get Error: ", err)
    return nil, true
  }
  query = pg.DB.Rebind(query)

  // Select data
  tsHises := []*model.TransactionHistory{}
  err = pg.DB.SelectContext(c.GetContext(), &tsHises, query, argsTemp...)
  if err != nil {
    log.ErrorCtx(c, "Select GetTransHistoriesOfUser Error: ", err)
    return nil, true
  }
  if len(tsHises) > 0 {
    return tsHises, false
  }
  return tsHises, false
}

// GetTopupTransHistoriesByFilter gets transaction histories by filter
func (pg *pgRepo) GetTopupTransHistoriesByFilter(c *cmContext.CustomContext, paramsReq req.FilterParams) (rs []*model.TopupTransactionHistory, getErr bool) {
  args := structs.Map(paramsReq)
  args["page"] = paramsReq.Page * paramsReq.PageSize
  args["statuses"] = []string{
    enum.TopupTransactionStatus.Str(),
  }

  q :=
    `SELECT payee->'payee'->>'user_id' payee_id, 
       			payer->'payer'->>'user_id' payer_id, 
       			payer->'payer'->>'user_name' payer_name, 
       			documents, description, change_value, created_at
		FROM transaction_history 
		WHERE transaction_type IN (:statuses) %s
		ORDER BY %s
		OFFSET :page
      	LIMIT :page_size`
  log.ArgsCtx(c, "Get topup transaction histories of user", args)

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
    log.ErrorCtx(c, "Named Error: ", err)
    return nil, true
  }
  query, argsTemp, err = sqlx.In(query, argsTemp...)
  if err != nil {
    log.ErrorCtx(c, "SQLX.In() get Error: ", err)
    return nil, true
  }
  query = pg.DB.Rebind(query)

  // Select data
  tsHises := []*model.TopupTransactionHistory{}
  err = pg.DB.SelectContext(c.GetContext(), &tsHises, query, argsTemp...)
  if len(tsHises) == 0 && err != nil {
    log.ErrorCtx(c, "Select GetTopupTransHistoriesByFilter Error: ", err)
    return nil, true
  }
  if len(tsHises) > 0 {
    return tsHises, false
  }
  return nil, false
}

// GetTotalTopupTransHistoriesByFilter
func (pg *pgRepo) GetTotalTopupTransHistoriesByFilter(c *cmContext.CustomContext, paramsReq req.FilterParams) (count int, getErr bool) {
  args := structs.Map(paramsReq)
  args["statuses"] = []string{
    enum.TopupTransactionStatus.Str(),
  }

  q :=
    `SELECT COUNT(payee)
		FROM transaction_history 
		WHERE transaction_type IN (:statuses) %s`
  log.ArgsCtx(c, "Get total topup transaction histories of user", args)

  // Where Condition
  whereConditions := ""
  if paramsReq.StartDate != nil {
    whereConditions += "AND created_at >= :start_date "
  }
  if paramsReq.EndDate != nil {
    whereConditions += "AND created_at <= :end_date "
  }
  q = fmt.Sprintf(q, whereConditions)

  // Prepare query
  query, argsTemp, err := sqlx.Named(q, args)
  if err != nil {
    log.ErrorCtx(c, "Named Error: ", err)
    return 0, true
  }
  query, argsTemp, err = sqlx.In(query, argsTemp...)
  if err != nil {
    log.ErrorCtx(c, "SQLX.In() get Error: ", err)
    return 0, true
  }
  query = pg.DB.Rebind(query)

  rsNum := 0
  err = pg.DB.GetContext(c.GetContext(), &rsNum, query, argsTemp...)
  if err != nil {
    log.ErrorCtx(c, "GetTotalTopupTransHistoriesByFilter! Error: ", err)
    return 0, true
  }
  return rsNum, false
}
