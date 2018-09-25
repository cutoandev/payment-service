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

// GetWalletByUserID gets wallet by user id
func (pg *pgRepo) GetWalletByUserID(ctx context.Context, usID string, usRole int) (info *model.Wallet, getErr bool) {
	q :=
		`SELECT * 
		FROM wallet
		WHERE 
			user_id = $1 AND 
			user_role = $2 AND
			deleted_at IS NULL
		LIMIT 1`
	log.Infof("Get wallet has user_id: %s , user_role: %d", usID, usRole)

	wls := []*model.Wallet{}
	err := pg.DB.SelectContext(ctx, &wls, q, usID, usRole)
	if len(wls) == 0 && err != nil {
		log.Error("GetWalletByUserID Error: ", err)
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
		"allow_status":        enum.ActiveWallet.Int(),
		"balance_wallet_type": blType.String(),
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
