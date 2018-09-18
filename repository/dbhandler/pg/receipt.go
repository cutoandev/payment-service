package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"database/sql"
	"github.com/jmoiron/sqlx"
	"payment-service/model/enum"
	"payment-service/repository/model"
)

// CreateReceipt insert new receipt
func (pg *pgRepo) CreateReceipt(ctx context.Context, tx *sqlx.Tx, receipt model.Receipt) bool {
	q :=
		`
		INSERT INTO receipt(
			id, order_id, shipper_id, status, base_fare, distance, distance_unit_price, distance_fee, route_fee, stop_fee, surge, 
			waiting_minutes, waiting_unit_price, waiting_fee, 
			truck_ower_fee, booking_fee, promotion, sub_total, 
			vat, tips, total)
		VALUES (
			:id, :order_id, :shipper_id, :status, :base_fare, :distance, :distance_unit_price, :distance_fee, :route_fee, :stop_fee, :surge, 
			:waiting_minutes, :waiting_unit_price, :waiting_fee, 
			:truck_ower_fee, :booking_fee, :promotion, :sub_total, 
			:vat, :tips, :total)`

	var err error
	if tx != nil {
		_, err = tx.NamedExecContext(ctx, q, receipt)
	} else {
		_, err = pg.DB.NamedExecContext(ctx, q, receipt)
	}

	if err != nil {
		log.Warnf("Fail! CreateReceipt: %+v", receipt)
		log.Error(err)
		return false
	}
	return true
}

// LockReceipt will change receipt status to LOCKED
func (pg *pgRepo) LockReceipt(ctx context.Context, tx *sqlx.Tx, rcID string) bool {
	args := map[string]interface{}{
		"id":     rcID,
		"status": enum.LockedReceipt.Int(),
	}
	q :=
		`
		UPDATE receipt
		SET
			status = :status
		WHERE 
			id = :id AND 
			deleted_at IS NULL`
	log.Infof("Locking RECEIPT has ID %s", rcID)

	var rs sql.Result
	var err error
	if tx != nil {
		rs, err = tx.NamedExecContext(ctx, q, args)
	} else {
		rs, err = pg.DB.NamedExecContext(ctx, q, args)
	}

	if err != nil {
		log.Warnf("Fail! LockReceipt: %+v", args)
		log.Error(err)
		return false
	}

	if n, _ := rs.RowsAffected(); n == 0 {
		log.Warnf("Fail! LockReceipt receipt id: %s", rcID)
		return false
	}
	return true
}

// GetReceiptByOrderID gets receipt by order id
func (pg *pgRepo) GetReceiptByID(ctx context.Context, odID string) (rc *model.Receipt, getErr bool) {
	q :=
		`SELECT * 
		FROM receipt
		WHERE 
			id = $1 AND 
			deleted_at IS NULL
		LIMIT 1`

	rcs := []*model.Receipt{}
	err := pg.DB.SelectContext(ctx, &rcs, q, odID)
	if len(rcs) == 0 && err != nil {
		log.Error("Fail! GetReceiptByID. Error: ", err)
		return nil, true
	}
	if len(rcs) > 0 {
		return rcs[0], false
	}
	return nil, false
}

// GetReceiptByOrderID gets receipt by order id
func (pg *pgRepo) GetReceiptByOrderID(ctx context.Context, odID string) (rc *model.Receipt, getErr bool) {
	q :=
		`SELECT * 
		FROM receipt
		WHERE 
			order_id = $1 AND 
			deleted_at IS NULL
		LIMIT 1`

	rcs := []*model.Receipt{}
	err := pg.DB.SelectContext(ctx, &rcs, q, odID)
	if len(rcs) == 0 && err != nil {
		log.Error("Fail! GetReceiptByOrderID. Error: ", err)
		return nil, true
	}
	if len(rcs) > 0 {
		return rcs[0], false
	}
	return nil, false
}

// RemoveReceipt remove receipt permanently by ID
func (pg *pgRepo) RemoveReceiptByOrderID(ctx context.Context, tx *sqlx.Tx, odID string) bool {
	q :=
		`DELETE FROM receipt
		WHERE 
			order_id = $1 AND 
			status != $2`

	var err error
	if tx != nil {
		_, err = tx.ExecContext(ctx, q, odID, enum.LockedReceipt)
	} else {
		_, err = pg.DB.ExecContext(ctx, q, odID, enum.LockedReceipt)
	}

	if err != nil {
		log.Warnf("Fail! RemoveReceiptByOrderID has ORDER ID: %s", odID)
		log.Error("Rollback fail!", err)
		return false
	}
	return true
}
