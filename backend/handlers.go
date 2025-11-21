package main
import(
"net/http"
"time"
"github.com/dgrijalva/jwt-go"
"github.com/gin-gonic/gin"
"golang.org/x/crypto/bcrypt"
"gorm.io/gorm"
)
// Utility: create JWT for user
funccreateToken (userIDuint)(string,error){
claims:=jwt.MapClaims {
"user_id" :userID,
"exp":time.Now().Add(24*time.Hour).Unix(),
}
token:=jwt.NewWithClaims (jwt.SigningMethodHS256 ,claims)
returntoken.SignedString (jwtSecret )
}
4
// POST /users
funcCreateUser (c*gin.Context){
varreqstruct{
Username string`json:"username"`
Password string`json:"password"`
}
iferr:=c.ShouldBindJSON (&req);err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"invalid payload" })
return
}
ifreq.Username ==""||req.Password ==""{
c.JSON(http.StatusBadRequest ,gin.H{"error":"username and password
required" })
return
}
hashed,err:=bcrypt.GenerateFromPassword ([]byte(req.Password ),
bcrypt.DefaultCost )
iferr!=nil{
c.JSON(http.StatusInternalServerError ,gin.H{"error":"failed to hash
password" })
return
}
u:=User{Username :req.Username ,Password :string(hashed)}
iferr:=db.Create(&u).Error;err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"could not create user
(maybe username exists)" })
return
}
c.JSON(http.StatusCreated ,gin.H{"id":u.ID,"username" :u.Username })
}
// GET /users
funcListUsers (c*gin.Context){
varusers[]User
db.Find(&users)
// hide passwords
out:=make([]gin.H,0,len(users))
for_,u:=rangeusers{
out=append(out,gin.H{"id":u.ID,"username" :u.Username })
}
c.JSON(http.StatusOK ,out)
}
// POST /users/login
funcLogin(c*gin.Context){
varreqstruct{
Username string`json:"username"`
Password string`json:"password"`
5
}
iferr:=c.ShouldBindJSON (&req);err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"invalid payload" })
return
}
varuUser
iferr:=db.Where("username = ?" ,req.Username ).First(&u).Error;err!=
nil{
c.JSON(http.StatusUnauthorized ,gin.H{"error":"invalid username/
password" })
return
}
iferr:=bcrypt.CompareHashAndPassword ([]byte(u.Password ),
[]byte(req.Password ));err!=nil{
c.JSON(http.StatusUnauthorized ,gin.H{"error":"invalid username/
password" })
return
}
tokenStr ,err:=createToken (u.ID)
iferr!=nil{
c.JSON(http.StatusInternalServerError ,gin.H{"error":"could not create
token"})
return
}
// Save token to user so only one active token exists
u.Token=tokenStr
db.Save(&u)
c.JSON(http.StatusOK ,gin.H{"token":tokenStr })
}
// POST /items
funcCreateItem (c*gin.Context){
varitItem
iferr:=c.ShouldBindJSON (&it);err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"invalid payload" })
return
}
iferr:=db.Create(&it).Error;err!=nil{
c.JSON(http.StatusInternalServerError ,gin.H{"error":"could not create
item"})
return
}
c.JSON(http.StatusCreated ,it)
}
// GET /items
funcListItems (c*gin.Context){
varitems[]Item
6
db.Find(&items)
c.JSON(http.StatusOK ,items)
}
// POST /carts -> add item to user's cart (auth required)
funcAddToCart (c*gin.Context){
varreqstruct{
ItemIDuint`json:"item_id"`
}
iferr:=c.ShouldBindJSON (&req);err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"invalid payload" })
return
}
uid:=c.GetUint("user_id" )
// Verify token matches user's saved token -> ensures single-session
tokenStr ,_:=c.Get("token_str" )
varuUser
iferr:=db.First(&u,uid).Error;err!=nil{
c.JSON(http.StatusUnauthorized ,gin.H{"error":"user not found" })
return
}
ifu.Token!=tokenStr {
c.JSON(http.StatusUnauthorized ,gin.H{"error":"token revoked or
invalid" })
return
}
// ensure item exists
varitItem
iferr:=db.First(&it,req.ItemID).Error;err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"item not found" })
return
}
// get or create cart for user
varcartCart
err:=db.Preload("Items.Item" ).Where("user_id = ?" ,uid).First(&cart).Error
iferr!=nil{
iferr==gorm.ErrRecordNotFound {
cart=Cart{UserID:uid}
db.Create(&cart)
}else{
c.JSON(http.StatusInternalServerError ,gin.H{"error":"db error" })
return
}
}
// add item to cart
ci:=CartItem {CartID:cart.ID,ItemID:it.ID}
iferr:=db.Create(&ci).Error;err!=nil{
c.JSON(http.StatusInternalServerError ,gin.H{"error":"could not add
7
item to cart" })
return
}
db.Preload("Items.Item" ).First(&cart,cart.ID)
c.JSON(http.StatusOK ,cart)
}
// GET /carts -> list all carts (admin-like)
funcListCarts (c*gin.Context){
varcarts[]Cart
db.Preload("Items.Item" ).Find(&carts)
c.JSON(http.StatusOK ,carts)
}
// POST /orders -> convert cart to order (auth required)
funcCreateOrder (c*gin.Context){
varreqstruct{
CartIDuint`json:"cart_id"`
}
iferr:=c.ShouldBindJSON (&req);err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"invalid payload" })
return
}
uid:=c.GetUint("user_id" )
tokenStr ,_:=c.Get("token_str" )
varuUser
iferr:=db.First(&u,uid).Error;err!=nil{
c.JSON(http.StatusUnauthorized ,gin.H{"error":"user not found" })
return
}
ifu.Token!=tokenStr {
c.JSON(http.StatusUnauthorized ,gin.H{"error":"token revoked or
invalid" })
return
}
// ensure cart belongs to user
varcartCart
iferr:=db.Where("id = ? AND user_id = ?" ,req.CartID,
uid).First(&cart).Error;err!=nil{
c.JSON(http.StatusBadRequest ,gin.H{"error":"cart not found or doesn't
belong to you" })
return
}
ord:=Order{UserID:uid,CartID:cart.ID,CreatedAt :time.Now()}
iferr:=db.Create(&ord).Error;err!=nil{
c.JSON(http.StatusInternalServerError ,gin.H{"error":"could not create
order"})
return
8
}
c.JSON(http.StatusCreated ,ord)
}
// GET /orders -> list orders for the logged-in user
funcListOrders (c*gin.Context){
uid:=c.GetUint("user_id" )
varorders[]Order
db.Where("user_id = ?" ,uid).Find(&orders)
c.JSON(http.StatusOK ,orders)
}