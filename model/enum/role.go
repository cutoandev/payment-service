package enum

import "strings"

// UserRole uses for all model
type UserRole int

const (
	// UnknownUserRole is default status
	UnknownUserRole UserRole = 0
	// DriverRole is default status
	DriverRole UserRole = 1
	// ShipperRole uses when user was activated
	ShipperRole UserRole = 2
	// AdminRole uses when user is Admin
	AdminRole UserRole = 3
)

func (s UserRole) String() string {
	switch s {
	case DriverRole:
		return "Driver"
	case ShipperRole:
		return "Shipper"
	case AdminRole:
		return "Admin"
	default:
		return ""
	}
}

// Int parses enum to int
func (s UserRole) Int() int {
	switch s {
	case DriverRole:
		return int(DriverRole)
	case ShipperRole:
		return int(ShipperRole)
	case AdminRole:
		return int(AdminRole)
	default:
		return int(UnknownUserRole)
	}
}

// GetUserRoleEnum : return const by id
func GetUserRoleEnum(s string) UserRole {
	switch strings.ToLower(s) {
	case "driver":
		return DriverRole
	case "shipper":
		return ShipperRole
	case "admin":
		return AdminRole
	default:
		return UnknownUserRole
	}
}

// GetUserRoleEnumByInt : return const by id
func GetUserRoleEnumByInt(index int) UserRole {
	switch index {
	case 1:
		return DriverRole
	case 2:
		return ShipperRole
	case 3:
		return AdminRole
	default:
		return UnknownUserRole
	}
}
