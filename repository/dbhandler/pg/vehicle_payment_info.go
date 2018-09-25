package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	"context"
	"payment-service/repository/model"
)

// GetVehiclePaymentInfoByID gets vehicle payment info by id
func (pg *pgRepo) GetVehiclePaymentInfoByID(ctx context.Context, id string) (info *model.VehiclePaymentInfo, getErr bool) {
	q :=
		`SELECT * 
		FROM "vehicle_payment_info" vh_info
		WHERE vh_info.ID = $1 AND vh_info.deleted_at IS NULL
		LIMIT 1`

	bks := []*model.VehiclePaymentInfo{}
	err := pg.DB.SelectContext(ctx, &bks, q, id)
	if len(bks) == 0 && err != nil {
		log.Error("GetVehiclePaymentInfoByID Error: ", err)
		return nil, true
	}
	if len(bks) > 0 {
		return bks[0], false
	}
	return nil, false
}
