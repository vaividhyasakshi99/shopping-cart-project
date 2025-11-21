importReact,{useEffect ,useState }from'react'
importLoginfrom'./Login'
importItemsfrom'./Items'
importAPI,{setToken }from'./api'
14
exportdefault function App(){
const[loggedIn ,setLoggedIn ]=useState (false)
useEffect (()=>{
constt=localStorage .getItem('token')
if(t){
setToken (t)
setLoggedIn (true)
}
},[])
if(!loggedIn )return<LoginonLogin={()=>setLoggedIn (true)}/>
return<Items/>
}
Postman collection (postman_collection.json)
{
"info":{
"name":"Shopping Cart API" ,
"schema" :"https://schema.getpostman.com/json/collection/v2.1.0/
collection.json"
},
"item":[
{"name":"Create User" ,"request" :{"method" :"POST","header" :[],"url":
{"raw":"http://localhost:8080/users" },"body":{"mode":"raw","raw":"{\n
\"username\": \"alice\",\n  \"password\": \"password123\"\n}" }}},
{"name":"Login","request" :{"method" :"POST","header" :[],"url":
{"raw":"http://localhost:8080/users/login" },"body":{"mode":"raw","raw":
"{\n  \"username\": \"alice\",\n  \"password\": \"password123\"\n}" }}},
{"name":"Create Item" ,"request" :{"method" :"POST","header" :[],"url":
{"raw":"http://localhost:8080/items" },"body":{"mode":"raw","raw":"{\n
\"name\": \"Pen\",\n  \"price\": 10.5\n}" }}},
{"name":"List Items" ,"request" :{"method" :"GET","header" :[],"url":
{"raw":"http://localhost:8080/items" }}},
{"name":"Add To Cart" ,"request" :{"method" :"POST","header" :[{"key":
"Authorization" ,"value":"Bearer {{token}}" }],"url":{"raw":"http://
localhost:8080/carts" },"body":{"mode":"raw","raw":"{\n  \"item_id\":
1\n}"}}},
{"name":"List Carts" ,"request" :{"method" :"GET","header" :[{"key":
"Authorization" ,"value":"Bearer {{token}}" }],"url":{"raw":"http://
localhost:8080/carts" }}},
{"name":"Create Order" ,"request" :{"method" :"POST","header" :[{"key":
15
"Authorization" ,"value":"Bearer {{token}}" }],"url":{"raw":"http://
localhost:8080/orders" },"body":{"mode":"raw","raw":"{\n  \"cart_id\":
1\n}"}}},
{"name":"List Orders" ,"request" :{"method" :"GET","header" :[{"key":
"Authorization" ,"value":"Bearer {{token}}" }],"url":{"raw":"http://
localhost:8080/orders" }}}
]
}