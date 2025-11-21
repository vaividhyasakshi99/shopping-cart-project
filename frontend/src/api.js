importaxiosfrom'axios'
constAPI=axios.create({baseURL:'http://localhost:8080' })
exportfunction setToken (token){
API.defaults .headers.common['Authorization' ]=`Bearer ${token}`
}
exportdefault API
11