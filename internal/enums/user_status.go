package enums

type UserStatus int

const (
	UserStatusUnknown  UserStatus = 0
	UserStatusActive   UserStatus = 1
	UserStatusDisabled UserStatus = 2
	UserStatusDeleted  UserStatus = 3
)
