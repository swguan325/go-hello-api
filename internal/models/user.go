package models

// User maps to existing table GO_USERS (no automigrate).
type User struct {
	SeqNbr   uint   `gorm:"column:SEQ_NBR;primaryKey" json:"seqNbr"`
	Email    string `gorm:"column:EMAIL" json:"email"`
	Password string `gorm:"column:PSWD" json:"password"`
}

// TableName binds this model to GO_USERS
func (User) TableName() string { return "GO_USERS" }
