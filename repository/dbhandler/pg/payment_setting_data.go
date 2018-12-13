package pg

import (
	"bitbucket.org/exgo-microservices/exgo-common/log"
	cmEnum "bitbucket.org/exgo-microservices/exgo-common/model/enum"
	"context"
	"payment-service/repository/model"
)

const FomularVesion = "V3_20181130"

// GetPaymentSettingDataByRole gets vehicle payment info by id
func (pg *pgRepo) GetPaymentSettingDataByRole(ctx context.Context, vhType string, role cmEnum.UserRole) (info *model.PaymentSettingData, getErr bool) {
	q :=
		`SELECT * 
		FROM "payment_setting_data"
		WHERE 
			vehicle_type = $1 AND 
			user_role = $2 AND 
			version = $3 AND
			deleted_at IS NULL
		LIMIT 1`
	log.InfofCtx(ctx, "Get vehicle payment info has vehicle type %s and role %s", vhType, role.Str())

	bks := []*model.PaymentSettingData{}
	err := pg.DB.SelectContext(ctx, &bks, q, vhType, role.Str(), FomularVesion)
	if len(bks) == 0 && err != nil {
		log.ErrorCtx(ctx, "GetPaymentSettingDataByRole Error: ", err)
		return nil, true
	}
	if len(bks) > 0 {
		return bks[0], false
	}
	return nil, false
}
