package pg

import (
	cmContext "bitbucket.org/exgo-microservices/exgo-common/context"
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"github.com/jmoiron/sqlx"
	"payment-service/repository/model"
)

// CreateEstimationHistory insert new estimation history
func (pg *pgRepo) CreateEstimationHistory(c cmContext.CustomContext, tx *sqlx.Tx, estHistory model.EstimationHistory) bool {
	q :=
		`
		INSERT INTO estimation_history(
			id, order_id, shipper_id, order_info, payment_setting_data)
		VALUES (
			:id, :order_id, :shipper_id, :order_info, :payment_setting_data)`
	log.InfofCtx(c, "Create history for estimation request")

	var err error
	if tx != nil {
		_, err = tx.NamedExecContext(c.GetContext(), q, estHistory)
	} else {
		_, err = pg.DB.NamedExecContext(c.GetContext(), q, estHistory)
	}

	if err != nil {
		log.WarnfCtx(c, "Fail! CreateEstimationHistory: %+v", estHistory)
		log.ErrorCtx(c, err)
		return false
	}
	return true
}
