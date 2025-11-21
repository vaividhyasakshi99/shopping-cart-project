package main
import(
"log"
"github.com/gin-gonic/gin"
"gorm.io/driver/sqlite"
"gorm.io/gorm"
)
vardb*gorm.DB
funcmain(){
varerrerror
db,err=gorm.Open(sqlite.Open("shopping.db" ),&gorm.Config{})
iferr!=nil{
log.Fatal("failed to connect database: " ,err)
}
// Migrate
db.AutoMigrate (&User{},&Item{},&Cart{},&CartItem {},&Order{})
r:=gin.Default()
// Public
r.POST("/users" ,CreateUser )
r.GET("/users" ,ListUsers )
r.POST("/users/login" ,Login)
r.POST("/items" ,CreateItem )
r.GET("/items" ,ListItems )
// Authenticated
9
auth:=r.Group("/",AuthMiddleware ())
auth.POST("/carts" ,AddToCart )
auth.GET("/carts" ,ListCarts )
auth.POST("/orders" ,CreateOrder )
auth.GET("/orders" ,ListOrders )
log.Println("listening on :8080" )
r.Run(":8080")
}