package main
import(
"time"
"gorm.io/gorm"
)
// User model
typeUserstruct{
ID uint`gorm:"primaryKey" json:"id"`
Username string`gorm:"uniqueIndex;not null" json:"username"`
Password string`gorm:"not null" json:"-"` // hashed
Token string`gorm:"size:512" json:"token"`
CreatedAt time.Time
}
// Item model
typeItemstruct{
IDuint `gorm:"primaryKey" json:"id"`
Namestring `json:"name"`
Pricefloat64 `json:"price"`
}
// Cart model (one cart per user)
typeCartstruct{
IDuint `gorm:"primaryKey" json:"id"`
UserIDuint `gorm:"uniqueIndex" json:"user_id"`
Items[]CartItem `json:"items"`
}
// CartItem model
typeCartItem struct{
IDuint`gorm:"primaryKey" json:"id"`
CartIDuint`json:"cart_id"`
ItemIDuint`json:"item_id"`
ItemItem`gorm:"foreignKey:ItemID" json:"item"`
}
// Order model
2
typeOrderstruct{
ID uint `gorm:"primaryKey" json:"id"`
UserID uint `json:"user_id"`
CartID uint `json:"cart_id"`
CreatedAt time.Time`json:"created_at"`
}