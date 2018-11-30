package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"github.com/jmoiron/sqlx"
	"payment-service/repository/model"
)

// CreateEstimationHistory insert new estimation history
func (pg *pgRepo) CreateEstimationHistory(ctx context.Context, tx *sqlx.Tx, estHistory model.EstimationHistory) bool {
	q :=
		`
		INSERT INTO estimation_history(
			id, order_id, shipper_id, order_info, payment_setting_data)
		VALUES (
			:id, :order_id, :shipper_id, :order_info, :payment_setting_data)`

	var err error
	if tx != nil {
		_, err = tx.NamedExecContext(ctx, q, estHistory)
	} else {
		_, err = pg.DB.NamedExecContext(ctx, q, estHistory)
	}

	if err != nil {
		log.Warnf("Fail! CreateEstimationHistory: %+v", estHistory)
		log.Error(err)
		return false
	}
	return true
}
