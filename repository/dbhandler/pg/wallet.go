package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"payment-service/model/enum"
	"payment-service/repository/model"
)

// CreateWallet will create wallet for user
func (pg *pgRepo) CreateWallet(ctx context.Context, tx *sqlx.Tx, wl model.Wallet) bool {
	q :=
		`INSERT INTO wallet
			(id, user_id, user_role, status)
		VALUES 
			(:id, :user_id, :user_role, :status)`
	log.Args("Create wallet", wl)

	var rs sql.Result
	var err error
	if tx != nil {
		rs, err = tx.NamedExecContext(ctx, q, wl)
	} else {
		rs, err = pg.DB.NamedExecContext(ctx, q, wl)
	}

	if err != nil {
		log.Args("Fail! CreateWallet", wl)
		log.Error(err)
		return false
	}

	if n, _ := rs.RowsAffected(); n == 0 {
		log.Warnf("Fail! CreateWallet: %+v", wl)
		return false
	}
	return true
}

// GetWalletByUserID gets wallet by user id
func (pg *pgRepo) GetWalletByUserID(ctx context.Context, usID string) (info *model.Wallet, getErr bool) {
	q :=
		`SELECT * 
		FROM wallet
		WHERE user_id = $1 AND deleted_at IS NULL
		LIMIT 1`
	log.Infof("Get wallet has user id %s", usID)

	wls := []*model.Wallet{}
	err := pg.DB.SelectContext(ctx, &wls, q, usID)
	if len(wls) == 0 && err != nil {
		log.Error("GetWalletByID Error: ", err)
		return nil, true
	}
	if len(wls) > 0 {
		return wls[0], false
	}
	return nil, false
}

// UpdateMoneyForWallet will update available + ledger balance for wallet
func (pg *pgRepo) UpdateMoneyForWallet(ctx context.Context, tx *sqlx.Tx, wl model.Wallet) bool {
	args := map[string]interface{}{
		"id":                wl.ID,
		"available_balance": wl.AvailableBalance,
		"ledger_balance":    wl.LedgerBalance,
		"allow_status":      enum.ActiveWallet.Int(),
	}
	q :=
		`UPDATE wallet
		SET available_balance = :available_balance, ledger_balance = :ledger_balance
		WHERE 
			id = :id AND 
			status = :allow_status AND
			deleted_at IS NULL`
	log.Args("Update money for wallet", wl)

	var rs sql.Result
	var err error
	if tx != nil {
		rs, err = tx.NamedExec(q, args)
	} else {
		rs, err = pg.DB.NamedExecContext(ctx, q, args)
	}

	if err != nil {
		log.Args("Error! UpdateMoneyForWallet", wl)
		log.Error(err)
		return false
	}

	if n, _ := rs.RowsAffected(); n == 0 {
		log.Args("Fail! UpdateMoneyForWallet", wl)
		return false
	}
	return true
}
