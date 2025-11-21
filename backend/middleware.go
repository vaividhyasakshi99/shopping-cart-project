package main
import(
"fmt"
"net/http"
"strings"
"github.com/dgrijalva/jwt-go"
"github.com/gin-gonic/gin"
)
varjwtSecret =[]byte("replace-with-strong-secret" )
// AuthMiddleware verifies the Authorization header and sets user ID in context
funcAuthMiddleware ()gin.HandlerFunc {
returnfunc(c*gin.Context){
auth:=c.GetHeader ("Authorization" )
ifauth==""{
c.AbortWithStatusJSON (http.StatusUnauthorized ,gin.H{"error":
"missing Authorization header" })
return
}
parts:=strings.Split(auth," ")
iflen(parts)!=2||parts[0]!="Bearer" {
c.AbortWithStatusJSON (http.StatusUnauthorized ,gin.H{"error":
"invalid Authorization header" })
return
}
tokenStr :=parts[1]
token,err:=jwt.Parse(tokenStr ,func(token*jwt.Token)(interface {},
error){
if_,ok:=token.Method.(*jwt.SigningMethodHMAC );!ok{
returnnil,fmt.Errorf("unexpected signing method" )
}
returnjwtSecret ,nil
})
iferr!=nil||!token.Valid{
3
c.AbortWithStatusJSON (http.StatusUnauthorized ,gin.H{"error":
"invalid token" })
return
}
claims,ok:=token.Claims.(jwt.MapClaims )
if!ok{
c.AbortWithStatusJSON (http.StatusUnauthorized ,gin.H{"error":
"invalid token claims" })
return
}
uidf,ok:=claims["user_id" ].(float64)
if!ok{
c.AbortWithStatusJSON (http.StatusUnauthorized ,gin.H{"error":
"invalid user id in token" })
return
}
c.Set("user_id" ,uint(uidf))
c.Set("token_str" ,tokenStr )
c.Next()
}
}