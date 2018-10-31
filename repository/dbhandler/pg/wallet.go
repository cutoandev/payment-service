package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"database/sql"
	"fmt"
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

// GetWalletByUser gets wallet by user id
func (pg *pgRepo) GetWalletByUser(ctx context.Context, usID string, usRole string) (info *model.Wallet, getErr bool) {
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
	log.Infof("Get wallet has user_id: %s , user_role: %s", usID, usRole)

	nstmt, err := pg.DB.PrepareNamed(q)
	if err != nil {
		log.Error("PrepareNamed Error: ", err)
		return nil, true
	}

	wls := []*model.Wallet{}
	err = nstmt.SelectContext(ctx, &wls, args)
	if len(wls) == 0 && err != nil {
		log.Error("GetWalletByUser Error: ", err)
		return nil, true
	}
	if len(wls) > 0 {
		return wls[0], false
	}
	return nil, false
}

// UpdateBalanceWallet will update available + ledger balance for wallet
func (pg *pgRepo) UpdateBalanceWallet(ctx context.Context, tx *sqlx.Tx, wl model.Wallet, money float64, blType enum.BalanceType) bool {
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
	log.Args("Update money for wallet", wl)

	var rs sql.Result
	var err error
	if tx != nil {
		rs, err = tx.NamedExec(q, args)
	} else {
		rs, err = pg.DB.NamedExecContext(ctx, q, args)
	}

	if err != nil {
		log.Args("Error! TopupWallet", wl)
		log.Error(err)
		return false
	}

	if n, _ := rs.RowsAffected(); n == 0 {
		log.Args("Fail! TopupWallet", wl)
		return false
	}
	return true
}
