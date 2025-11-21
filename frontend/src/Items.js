importReact,{useEffect ,useState }from'react'
importAPIfrom'./api'
12
exportdefault function Items(){
const[items,setItems ]=useState ([])
asyncfunction load(){
constres=awaitAPI.get('/items' )
setItems (res.data)
}
useEffect (()=>{load()},[])
asyncfunction addToCart (itemId){
try{
awaitAPI.post('/carts' ,{item_id:itemId})
alert('Item added to cart' )
}catch(err){
alert('Error adding to cart' )
}
}
asyncfunction showCart (){
try{
constres=awaitAPI.get('/carts' )
// find the cart for current user by token-association: backend returns
all carts
// For simplicity, show raw cart items
constcarts=res.data
consttxt=JSON.stringify (carts,null,2)
alert(txt)
}catch(err){
alert('Error fetching carts' )
}
}
asyncfunction showOrders (){
try{
constres=awaitAPI.get('/orders' )
constids=res.data.map(o=>o.id)
alert('Orders: ' +JSON.stringify (ids))
}catch(err){
alert('Error fetching orders' )
}
}
asyncfunction checkout (){
try{
// naive: fetch my cart, then call order with first cart id belonging to
user
constres=awaitAPI.get('/carts' )
13
constcarts=res.data
// choose the cart that has items and belongs to current user. The backend
returns only carts, and auth ensures this is for the user when listing carts via
token.
if(!carts||carts.length===0){
alert('No cart found' )
return
}
// backend's GET /carts returns all carts — in our flow, it will return
only the user's cart when auth used
constcart=carts[0]
awaitAPI.post('/orders' ,{cart_id:cart.id})
alert('Order successful' )
load()
}catch(err){
alert('Checkout failed' )
}
}
return(
<divstyle={{padding:20}}>
<divstyle={{display:'flex',gap:10,marginBottom :10}}>
<buttononClick={checkout }>Checkout </button>
<buttononClick={showCart }>Cart</button>
<buttononClick={showOrders }>OrderHistory</button>
</div>
<h2>Items</h2>
<ul>
{items.map(it=>(
<likey={it.id}style={{marginBottom :8}}>
<b>{it.name}</b> — ₹{it.price}
<buttonstyle={{marginLeft :10}}onClick={()=>addToCart (it.id)}
>Add</button>
</li>
))}
</ul>
</div>
)
}