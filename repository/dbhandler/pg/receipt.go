package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"github.com/jmoiron/sqlx"
	"payment-service/repository/model"
)

// CreateReceipt insert new receipt
func (pg *pgRepo) CreateReceipt(ctx context.Context, tx *sqlx.Tx, receipt model.Receipt) bool {
	q :=
		`
		INSERT INTO receipt(
			id, order_id, shipper_id, base_fare, distance, distance_unit_price, distance_fee, route_fee, stop_fee, surge, 
			waiting_minutes, waiting_unit_price, waiting_fee, 
			truck_ower_fee, booking_fee, promotion, sub_total, 
			vat, tips, total)
		VALUES (
			:id, :order_id, :shipper_id, :base_fare, :distance, :distance_unit_price, :distance_fee, :route_fee, :stop_fee, :surge, 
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
