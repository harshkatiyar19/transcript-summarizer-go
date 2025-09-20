package models

type User struct {
	ID        uint      `gorm:"column:id;primaryKey;type:integer;autoIncrement"`
	Name      string    `gorm:"column:name;not null;type:varchar(255)"`
	Phone     string    `gorm:"column:phone;not null;type:text;unique"`
	Password  string    `gorm:"column:password;not null;type:text"`
	Summaries []Summary `gorm:"foreignKey:UserID"`
}
