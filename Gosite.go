package main
import ("fmt" "net/http" "html/template")
func cardSiteHandler(w http.ResponseWriter,r *http.Request){
    p := "intelligence"
    t,_ = template.ParseFiles("cardsite.html")
    t.execute(w,p)
}
}
func loginHandler(w http.ResponseWriter,r *http.Request){
    p := "intelligence"
    t,_ = template.ParseFiles("login.html")
    t.execute(w,p)
}
func indexHandler(w http.ResponseWriter,r *http.Request){
    p := "intelligence"
    t,_ = template.ParseFiles("index.html")
    t.execute(w,p)
}

func main() {
    http.HandleFunc("/",indexHandler)
    http.HandleFunc("/card",cardSiteHandler)
    http.HandleFunc("/login",loginHandler)
    http.ListenAndServe(":8000",nil)
    
}