package pg

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/log"
  "database/sql"
  "fmt"
  "github.com/jmoiron/sqlx"
  "payment-service/model/enum"
  "payment-service/repository/model"
)

// CreateWallet will create wallet for user
func (pg *pgRepo) CreateWallet(c *cmContext.CustomContext, tx *sqlx.Tx, wl model.Wallet) bool {
  q :=
    `INSERT INTO wallet
			(id, user_id, user_role, status)
		VALUES 
			(:id, :user_id, :user_role, :status)`
  log.ArgsCtx(c, "Create wallet", wl)

  var rs sql.Result
  var err error
  if tx != nil {
    rs, err = tx.NamedExecContext(c.GetContext(), q, wl)
  } else {
    rs, err = pg.DB.NamedExecContext(c.GetContext(), q, wl)
  }

  if err != nil {
    log.Args("Fail! CreateWallet", wl)
    log.ErrorCtx(c, err)
    return false
  }

  if n, _ := rs.RowsAffected(); n == 0 {
    log.WarnfCtx(c, "Fail! CreateWallet: %+v", wl)
    return false
  }
  return true
}

// GetWalletByUser gets wallet by user id
func (pg *pgRepo) GetWalletByUser(c *cmContext.CustomContext, usID string, usRole string) (info *model.Wallet, getErr bool) {
  args := map[string]interface{}{
    "user_id":   usID,
    "user_role": usRole,
    "status":    enum.ActiveWallet.Str(),
  }
  q :=
    `SELECT * 
		FROM wallet
		WHERE 
			user_id = :user_id AND 
			user_role = :user_role AND
			deleted_at IS NULL AND
			status = :status
		LIMIT 1`
  log.ArgsCtx(c, "Get wallet of user", args)

  nstmt, err := pg.DB.PrepareNamed(q)
  if err != nil {
    log.ErrorCtx(c, "PrepareNamed Error: ", err)
    return nil, true
  }

  wls := []*model.Wallet{}
  err = nstmt.SelectContext(c.GetContext(), &wls, args)
  if len(wls) == 0 && err != nil {
    log.ErrorCtx(c, "GetWalletByUser Error: ", err)
    return nil, true
  }
  if len(wls) > 0 {
    return wls[0], false
  }
  return nil, false
}

// UpdateBalanceWallet will update available + ledger balance for wallet
func (pg *pgRepo) UpdateBalanceWallet(c *cmContext.CustomContext, tx *sqlx.Tx, wl model.Wallet, money float64, blType enum.BalanceType) bool {
  args := map[string]interface{}{
    "id":                  wl.ID,
    "money":               money,
    "allow_status":        enum.ActiveWallet.Str(),
    "balance_wallet_type": blType.Str(),
  }
  q :=
    `UPDATE wallet
		SET %s
		WHERE 
			id = :id AND 
			status = :allow_status AND
			deleted_at IS NULL`
  switch blType {
  case enum.BothBalanceType:
    q = fmt.Sprintf(q, "available_balance = available_balance + :money, ledger_balance = ledger_balance + :money")
  case enum.AvailableBalanceType:
    q = fmt.Sprintf(q, "available_balance = available_balance + :money")
  case enum.LedgerBalanceType:
    q = fmt.Sprintf(q, "ledger_balance = ledger_balance + :money")
  }
  log.ArgsCtx(c, "Update money for wallet", args)

  var rs sql.Result
  var err error
  if tx != nil {
    rs, err = tx.NamedExec(q, args)
  } else {
    rs, err = pg.DB.NamedExecContext(c.GetContext(), q, args)
  }

  if err != nil {
    log.Args("Error! TopupWallet", wl)
    log.ErrorCtx(c, err)
    return false
  }

  if n, _ := rs.RowsAffected(); n == 0 {
    log.Args("Fail! TopupWallet", wl)
    return false
  }
  return true
}
