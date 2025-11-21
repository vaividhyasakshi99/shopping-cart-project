importReact,{useState }from'react'
importAPI,{setToken }from'./api'
exportdefault function Login({onLogin }){
const[username ,setUsername ]=useState ('')
const[password ,setPassword ]=useState ('')
asyncfunction submit(e){
e.preventDefault ()
try{
constres=awaitAPI.post('/users/login' ,{username ,password })
consttoken=res.data.token
localStorage .setItem('token',token)
setToken (token)
onLogin()
}catch(err){
alert('Invalid username/password' )
}
}
return(
<divstyle={{padding:20}}>
<h2>Login</h2>
<formonSubmit ={submit}>
<div>
<inputplaceholder ="username" value={username }onChange ={e=>
setUsername (e.target.value)}/>
</div>
<div>
<inputplaceholder ="password" type="password" value={password }
onChange ={e=>setPassword (e.target.value)}/>
</div>
<buttontype="submit" >Login</button>
</form>
</div>
)
}