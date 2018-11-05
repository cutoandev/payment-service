package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"context"
	"payment-service/repository/model"
)

const FomularVesion = "20181001"

// GetVehiclePaymentInfoByRole gets vehicle payment info by id
func (pg *pgRepo) GetVehiclePaymentInfoByRole(ctx context.Context, vhType string, role cmEnum.UserRole) (info *model.VehiclePaymentInfo, getErr bool) {
	q :=
		`SELECT * 
		FROM "vehicle_payment_info"
		WHERE 
			vehicle_type = $1 AND 
			user_role = $2 AND 
			version = $3 AND
			deleted_at IS NULL
		LIMIT 1`

	log.Infof("Get vehicle payment info has vehicle type %s and role %s", vhType, role.Str())

	bks := []*model.VehiclePaymentInfo{}
	err := pg.DB.SelectContext(ctx, &bks, q, vhType, role.Str(), FomularVesion)
	if len(bks) == 0 && err != nil {
		log.Error("GetVehiclePaymentInfoByRole Error: ", err)
		return nil, true
	}
	if len(bks) > 0 {
		return bks[0], false
	}
	return nil, false
}
