import{createContext ,useContext ,useState ,useCallback }from"react";
constToastContext =createContext ();
exportconstuseToast =()=>useContext (ToastContext );
exportconstToastProvider =({children })=>{
const[toasts,setToasts ]=useState ([]);
constshowToast =useCallback ((message)=>{
setToasts ((prev)=>[...prev,message]);
setTimeout (()=>{
setToasts ((prev)=>prev.slice(1));
},3000);
},[]);
return(
<ToastContext .Provider value={{showToast }}>
{children }
<divclassName ="fixed top-4 right-4 flex flex-col gap-2 z-50" >
{toasts.map((msg,i)=>(
<div
key={i}
className ="bg-green-600 text-white px-4 py-2 rounded shadow-lg
animate-fade-in-up"
>
{msg}
</div>
))}
</div>
</ToastContext .Provider >
17
);
};