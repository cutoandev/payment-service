package pg

import (
  cmContext "gitlab.com/greensys1/common/context"
  "gitlab.com/greensys1/common/log"
  cmEnum "gitlab.com/greensys1/common/model/enum"
  "database/sql"
  "github.com/jmoiron/sqlx"
  "os"
  "payment-service/repository/model"
)

// GetPaymentSettingDataByRole gets vehicle payment info by id
func (pg *pgRepo) GetPaymentSettingDataByRole(c *cmContext.CustomContext, vhType string, role cmEnum.UserRole) (info *model.PaymentSettingData, getErr bool) {
  args := map[string]interface{}{
    "vehicle_type": vhType,
    "user_role":    role.Str(),
    "version":      os.Getenv("FORMULAR_VERSION"),
  }
  q :=
    `SELECT * 
		FROM "payment_setting_data"
		WHERE 
			vehicle_type = :vehicle_type AND 
			user_role = :user_role AND 
			version = :version AND
			deleted_at IS NULL
		LIMIT 1`
  log.InfofCtx(c, "Get vehicle payment info has vehicle type %s and role %s", vhType, role.Str())

  nstmt, err := pg.DB.PrepareNamed(q)
  if err != nil {
    log.ErrorCtx(c, "PrepareNamed Error: ", err)
    return nil, true
  }

  wls := []*model.PaymentSettingData{}
  err = nstmt.SelectContext(c.GetContext(), &wls, args)
  if len(wls) == 0 && err != nil {
    log.ErrorCtx(c, "GetPaymentSettingDataByRole Error: ", err)
    return nil, true
  }
  if len(wls) > 0 {
    return wls[0], false
  }
  return nil, false
}

// GetAllPaymentSetting gets all payment setting info
func (pg *pgRepo) GetAllPaymentSetting(c *cmContext.CustomContext) (rs []*model.PaymentSettingData, getErr bool) {
  args := map[string]interface{}{
    "version": os.Getenv("FORMULAR_VERSION"),
  }
  q :=
    `SELECT * 
		FROM "payment_setting_data"
		WHERE 
			version = :version AND
			deleted_at IS NULL`
  log.InfofCtx(c, "Get all payment setting")

  nstmt, err := pg.DB.PrepareNamed(q)
  if err != nil {
    log.ErrorCtx(c, "PrepareNamed Error: ", err)
    return nil, true
  }

  wls := []*model.PaymentSettingData{}
  err = nstmt.SelectContext(c.GetContext(), &wls, args)
  if len(wls) == 0 && err != nil {
    log.ErrorCtx(c, "GetAllPaymentSetting Error: ", err)
    return nil, true
  }
  if len(wls) > 0 {
    return wls, false
  }
  return nil, false
}

// InsertPaymentSettingData will update payment setting data
func (pg *pgRepo) InsertPaymentSettingData(c *cmContext.CustomContext, tx *sqlx.Tx, setting model.PaymentSettingData) bool {
  q :=
    `INSERT INTO "payment_setting_data"
			(vehicle_type, user_role, velocity, unit_price, unit_time_price, base_fare, stop_fee, waiting_fee, max_waiting_minutes,
			cancel_waiting_for_matching, cancel_driver_accepted, cancel_upcoming, cancel_start_trip,
			truck_operator_fee, truck_operator_profit, booking_fee, vat, version)
		VALUES
			(:vehicle_type, :user_role, :velocity, :unit_price, :unit_time_price, :base_fare, :stop_fee, :waiting_fee, :max_waiting_minutes,
			:cancel_waiting_for_matching, :cancel_driver_accepted, :cancel_upcoming, :cancel_start_trip,
			:truck_operator_fee, :truck_operator_profit, :booking_fee, :vat, :version)`
  log.ArgsCtx(c, "Insert payment setting data", setting)

  var err error
  if tx != nil {
    _, err = tx.NamedExecContext(c.GetContext(), q, setting)
  } else {
    _, err = pg.DB.NamedExecContext(c.GetContext(), q, setting)
  }

  if err != nil {
    log.WarnfCtx(c, "Fail! Insert payment setting data. Args: %+v", setting)
    log.ErrorCtx(c, err)
    return false
  }
  return true
}

// DeletePaymentSettingData will delete payment setting data
func (pg *pgRepo) DeletePaymentSettingData(c *cmContext.CustomContext, tx *sqlx.Tx, setting model.PaymentSettingData) bool {
  q :=
    `	UPDATE "payment_setting_data"
			SET deleted_at = now()
			WHERE version = :version AND
				vehicle_type = :vehicle_type AND
				deleted_at IS NULL`
  log.ArgsCtx(c, "Delete payment setting data", setting)

  var rs sql.Result
  var err error
  if tx != nil {
    rs, err = tx.NamedExecContext(c.GetContext(), q, setting)
  } else {
    rs, err = pg.DB.NamedExecContext(c.GetContext(), q, setting)
  }

  if err != nil {
    log.ErrorfCtx(c, "Fail! NamedExecContext. Error: %+v", err)
    return false
  }
  if n, err := rs.RowsAffected(); n == 0 || err != nil {
    log.WarnfCtx(c, "Fail! Delete payment setting data. Data: %+v", setting)
    if err != nil {
      log.ErrorCtx(c, err)
    }
    return false
  }
  return true
}
